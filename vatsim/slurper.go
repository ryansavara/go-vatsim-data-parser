package vatsim

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type SlurperFacilityType string

const (
	SlurperFacilityPilot SlurperFacilityType = "pilot"
	SlurperFacilityATC   SlurperFacilityType = "atc"
)

func (t SlurperFacilityType) IsPilot() bool { return t == SlurperFacilityPilot }

func (t SlurperFacilityType) IsATC() bool { return t == SlurperFacilityATC }

type LatLon struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type SlurperConnection struct {
	CID          int                 `json:"cid"`
	Callsign     string              `json:"callsign"`
	FacilityType SlurperFacilityType `json:"facility_type"`
	// Frequency is MHz, zero for pilots and ATIS.
	Frequency float64 `json:"frequency"`
	// VisualRange is nautical miles, zero for pilots.
	VisualRange int    `json:"visual_range"`
	Position    LatLon `json:"position"`
	// SecondaryPositions holds any extra points set by a controller. Unset
	// points reported as 0,0 are omitted.
	SecondaryPositions []LatLon `json:"secondary_positions,omitempty"`
}

// IsATIS reports whether the connection is an ATIS position, which the slurper
// sends as an atc connection with an _ATIS callsign.
func (c SlurperConnection) IsATIS() bool {
	return strings.HasSuffix(strings.ToUpper(c.Callsign), "_ATIS")
}

type SlurperUser struct {
	CID         int                 `json:"cid"`
	Connections []SlurperConnection `json:"connections"`
}

func (u *SlurperUser) Primary() (SlurperConnection, bool) {
	if u == nil || len(u.Connections) == 0 {
		return SlurperConnection{}, false
	}

	return u.Connections[0], true
}

func (u *SlurperUser) ByFacility(facilityType SlurperFacilityType) []SlurperConnection {
	if u == nil {
		return nil
	}

	var out []SlurperConnection

	for _, connection := range u.Connections {
		if connection.FacilityType == facilityType {
			out = append(out, connection)
		}
	}

	return out
}

func (u *SlurperUser) ATC() []SlurperConnection { return u.ByFacility(SlurperFacilityATC) }

// slurper CSV layout, one row per connection:
//
//	cid, callsign, facility type, frequency, visual range, lat, lon, <lat,lon>...
//
// optionally followed by a trailing comma and any number of secondary pairs.
const (
	slurperFixedFields    = 7
	slurperFirstSecondary = 7

	maxLatitude  = 90
	maxLongitude = 180
)

// ParseSlurperUser parses the CSV body of the slurper /users/info endpoint.
// An empty body means the user is offline and yields ErrUserNotFound.
func ParseSlurperUser(data []byte) (*SlurperUser, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, ErrUserNotFound
	}

	reader := csv.NewReader(bytes.NewReader(data))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrMalformedConnection, err)
	}

	user := &SlurperUser{}

	for i, record := range records {
		if blankRecord(record) {
			continue
		}

		conn, err := parseSlurperConnection(record)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, err)
		}

		if user.CID == 0 {
			user.CID = conn.CID
		}

		user.Connections = append(user.Connections, conn)
	}

	if len(user.Connections) == 0 {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func parseSlurperConnection(record []string) (SlurperConnection, error) {
	if len(record) < slurperFixedFields {
		return SlurperConnection{}, fmt.Errorf("%w: expected at least %d fields, got %d",
			ErrMalformedConnection, slurperFixedFields, len(record))
	}

	var conn SlurperConnection

	var err error

	conn.CID, err = parseIntField(record[0], "cid")
	if err != nil {
		return SlurperConnection{}, err
	}

	if conn.CID <= 0 {
		return SlurperConnection{}, fmt.Errorf("%w: cid %d", ErrInvalidValue, conn.CID)
	}

	conn.Callsign = strings.TrimSpace(record[1])
	if conn.Callsign == "" {
		return SlurperConnection{}, fmt.Errorf("%w: empty callsign", ErrInvalidValue)
	}

	conn.FacilityType = SlurperFacilityType(strings.ToLower(strings.TrimSpace(record[2])))
	if conn.FacilityType == "" {
		return SlurperConnection{}, fmt.Errorf("%w: empty facility type", ErrInvalidValue)
	}

	conn.Frequency, err = parseOptionalFloatField(record[3], "frequency")
	if err != nil {
		return SlurperConnection{}, err
	}

	if conn.Frequency < 0 {
		return SlurperConnection{}, fmt.Errorf("%w: negative frequency %v", ErrInvalidValue, conn.Frequency)
	}

	conn.VisualRange, err = parseOptionalIntField(record[4], "visual range")
	if err != nil {
		return SlurperConnection{}, err
	}

	if conn.VisualRange < 0 {
		return SlurperConnection{}, fmt.Errorf("%w: negative visual range %d", ErrInvalidValue, conn.VisualRange)
	}

	conn.Position.Latitude, err = parseCoordinateField(record[5], "latitude", maxLatitude)
	if err != nil {
		return SlurperConnection{}, err
	}

	conn.Position.Longitude, err = parseCoordinateField(record[6], "longitude", maxLongitude)
	if err != nil {
		return SlurperConnection{}, err
	}

	for i := slurperFirstSecondary; i < len(record); i += 2 {
		latField := record[i]

		lonField := ""
		if i+1 < len(record) {
			lonField = record[i+1]
		}

		latEmpty := strings.TrimSpace(latField) == ""
		lonEmpty := strings.TrimSpace(lonField) == ""

		switch {
		case latEmpty && lonEmpty:
			continue
		case latEmpty || lonEmpty:
			return SlurperConnection{}, fmt.Errorf(
				"%w: secondary position %d has an incomplete lat/lon pair",
				ErrMalformedConnection, i/2-3)
		}

		lat, err := parseCoordinateField(latField, "secondary latitude", maxLatitude)
		if err != nil {
			return SlurperConnection{}, err
		}

		lon, err := parseCoordinateField(lonField, "secondary longitude", maxLongitude)
		if err != nil {
			return SlurperConnection{}, err
		}

		if lat == 0 && lon == 0 {
			continue
		}

		conn.SecondaryPositions = append(conn.SecondaryPositions,
			LatLon{Latitude: lat, Longitude: lon})
	}

	return conn, nil
}

func blankRecord(record []string) bool {
	for _, field := range record {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}

	return true
}

func parseIntField(raw, name string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%w: parse %s %q: %w", ErrInvalidValue, name, raw, err)
	}

	return value, nil
}

func parseOptionalIntField(raw, name string) (int, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}

	return parseIntField(raw, name)
}

func parseFloatField(raw, name string) (float64, error) {
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0, fmt.Errorf("%w: parse %s %q: %w", ErrInvalidValue, name, raw, err)
	}

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("%w: parse %s %q: not a finite number", ErrInvalidValue, name, raw)
	}

	return value, nil
}

// parseCoordinateField rejects values outside -limit..limit so a malformed row
// cannot produce a position off the planet.
func parseCoordinateField(raw, name string, limit float64) (float64, error) {
	value, err := parseFloatField(raw, name)
	if err != nil {
		return 0, err
	}

	if value < -limit || value > limit {
		return 0, fmt.Errorf("%w: parse %s %q: outside -%g..%g", ErrInvalidValue, name, raw, limit, limit)
	}

	return value, nil
}

func parseOptionalFloatField(raw, name string) (float64, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}

	return parseFloatField(raw, name)
}
