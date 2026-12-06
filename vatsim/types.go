// Package vatsim parses the VATSIM live network data feed and the slurper user
// connections API.
package vatsim

import "time"

// Feed is the payload of the live data feed. See
// https://vatsim.dev/api/data-api/get-network-data.
type Feed struct {
	General         General          `json:"general"`
	Pilots          []Pilot          `json:"pilots"`
	Controllers     []Controller     `json:"controllers"`
	ATIS            []ATIS           `json:"atis"`
	Servers         []Server         `json:"servers"`
	Prefiles        []Prefile        `json:"prefiles"`
	Facilities      []Facility       `json:"facilities"`
	Ratings         []Rating         `json:"ratings"`
	PilotRatings    []PilotRating    `json:"pilot_ratings"`
	MilitaryRatings []MilitaryRating `json:"military_ratings"`
}

type General struct {
	Version int `json:"version"`
	// Reload is the minutes to wait before reloading the feed.
	//
	// Deprecated: read UpdateTimestamp.
	Reload int `json:"reload"`
	// Update is the generation time in the string format of the old API.
	//
	// Deprecated: read UpdateTimestamp.
	Update           string    `json:"update"`
	UpdateTimestamp  time.Time `json:"update_timestamp"`
	ConnectedClients int       `json:"connected_clients"`
	UniqueUsers      int       `json:"unique_users"`
}

type Pilot struct {
	CID            int     `json:"cid"`
	Name           string  `json:"name"`
	Callsign       string  `json:"callsign"`
	Server         string  `json:"server"`
	PilotRating    int     `json:"pilot_rating"`
	MilitaryRating int     `json:"military_rating"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	// Altitude is feet MSL, groundspeed is knots, heading is degrees magnetic.
	Altitude    int     `json:"altitude"`
	Groundspeed int     `json:"groundspeed"`
	Heading     int     `json:"heading"`
	Transponder string  `json:"transponder"`
	QNHInHg     float64 `json:"qnh_i_hg"`
	QNHInMB     int     `json:"qnh_mb"`
	// FlightPlan is nil when the pilot has not filed one.
	FlightPlan  *FlightPlan `json:"flight_plan"`
	LogonTime   time.Time   `json:"logon_time"`
	LastUpdated time.Time   `json:"last_updated"`
}

type FlightPlan struct {
	FlightRules         string `json:"flight_rules"`
	Aircraft            string `json:"aircraft"`
	AircraftFAA         string `json:"aircraft_faa"`
	AircraftShort       string `json:"aircraft_short"`
	Departure           string `json:"departure"`
	Arrival             string `json:"arrival"`
	Alternate           string `json:"alternate"`
	CruiseTAS           string `json:"cruise_tas"`
	RequestedAltitude   string `json:"altitude"`
	DepartureTime       string `json:"deptime"`
	EnrouteTime         string `json:"enroute_time"`
	FuelTime            string `json:"fuel_time"`
	Remarks             string `json:"remarks"`
	Route               string `json:"route"`
	RevisionID          int    `json:"revision_id"`
	AssignedTransponder string `json:"assigned_transponder"`
}

type Controller struct {
	CID      int    `json:"cid"`
	Name     string `json:"name"`
	Callsign string `json:"callsign"`
	// Frequency is MHz, e.g. "121.625".
	Frequency string `json:"frequency"`
	// Facility and Rating index Feed.Facilities and Feed.Ratings.
	Facility int    `json:"facility"`
	Rating   int    `json:"rating"`
	Server   string `json:"server"`
	// VisualRange is nautical miles.
	VisualRange int `json:"visual_range"`
	// TextATIS is nil when the controller set none.
	TextATIS    []string  `json:"text_atis"`
	LastUpdated time.Time `json:"last_updated"`
	LogonTime   time.Time `json:"logon_time"`
}

type ATIS struct {
	CID      int    `json:"cid"`
	Name     string `json:"name"`
	Callsign string `json:"callsign"`
	// Frequency is MHz.
	Frequency string `json:"frequency"`
	// Facility and Rating index Feed.Facilities and Feed.Ratings.
	Facility    int    `json:"facility"`
	Rating      int    `json:"rating"`
	Server      string `json:"server"`
	VisualRange int    `json:"visual_range"`
	// ATISCode is the current phonetic letter.
	ATISCode    string    `json:"atis_code"`
	TextATIS    []string  `json:"text_atis"`
	LastUpdated time.Time `json:"last_updated"`
	LogonTime   time.Time `json:"logon_time"`
}

type Server struct {
	Ident        string `json:"ident"`
	HostnameOrIP string `json:"hostname_or_ip"`
	Location     string `json:"location"`
	Name         string `json:"name"`
	// ClientsConnectionAllowed is the deprecated integer form of
	// ClientConnectionsAllowed.
	//
	// Deprecated: read ClientConnectionsAllowed.
	ClientsConnectionAllowed int  `json:"clients_connection_allowed"`
	ClientConnectionsAllowed bool `json:"client_connections_allowed"`
	IsSweatbox               bool `json:"is_sweatbox"`
}

type Prefile struct {
	CID         int        `json:"cid"`
	Name        string     `json:"name"`
	Callsign    string     `json:"callsign"`
	FlightPlan  FlightPlan `json:"flight_plan"`
	LastUpdated time.Time  `json:"last_updated"`
}

type Facility struct {
	ID    int    `json:"id"`
	Short string `json:"short"`
	Long  string `json:"long"`
}

type Rating struct {
	ID    int    `json:"id"`
	Short string `json:"short"`
	Long  string `json:"long"`
}

type PilotRating struct {
	ID        int    `json:"id"`
	ShortName string `json:"short_name"`
	LongName  string `json:"long_name"`
}

type MilitaryRating struct {
	ID        int    `json:"id"`
	ShortName string `json:"short_name"`
	LongName  string `json:"long_name"`
}
