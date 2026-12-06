// Package vnas parses the vNAS controller data feed.
//
// vNAS is a controller client layer on top of the VATSIM network used by US
// ARTCCs, so this feed covers only controllers connected through vNAS. The vatsim
// package's data feed covers controllers worldwide.
package vnas

import (
	"fmt"
	"strconv"
	"time"
)

const (
	LiveFeedURL      = "https://live.env.vnas.vatsim.net/data-feed/controllers.json"
	Sweatbox1FeedURL = "https://sweatbox1.env.vnas.vatsim.net/data-feed/controllers.json"
	Sweatbox2FeedURL = "https://sweatbox2.env.vnas.vatsim.net/data-feed/controllers.json"
	TestFeedURL      = "https://test.virtualnas.net/data-feed/controllers.json"
)

// InactiveFrequency is primaryFrequency when the controller has no active
// frequency.
const InactiveFrequency Frequency = 199_998_000

// Frequency is Hz, as sent by the feed.
type Frequency int64

func (f Frequency) MHz() float64 { return float64(f) / 1e6 }

func (f Frequency) String() string {
	return strconv.FormatFloat(f.MHz(), 'f', 3, 64)
}

// IsInactive reports whether the frequency is unset. A zero value, which means
// the field was missing, also counts as inactive.
func (f Frequency) IsInactive() bool { return f == InactiveFrequency || f == 0 }

type Feed struct {
	UpdatedAt   time.Time    `json:"updatedAt"`
	Controllers []Controller `json:"controllers"`
}

type Controller struct {
	ArtccID           string     `json:"artccId"`
	PrimaryFacilityID string     `json:"primaryFacilityId"`
	PrimaryPositionID string     `json:"primaryPositionId"`
	Role              Role       `json:"role"`
	Positions         []Position `json:"positions"`
	IsActive          bool       `json:"isActive"`
	IsObserver        bool       `json:"isObserver"`
	LoginTime         time.Time  `json:"loginTime"`
	VatsimData        VatsimData `json:"vatsimData"`
}

type Position struct {
	FacilityID        string       `json:"facilityId"`
	FacilityName      string       `json:"facilityName"`
	PositionID        string       `json:"positionId"`
	PositionName      string       `json:"positionName"`
	PositionShortName *string      `json:"positionShortName"`
	PositionType      PositionType `json:"positionType"`
	RadioName         string       `json:"radioName"`
	// DefaultCallsign is the login callsign and may differ from
	// VatsimData.Callsign.
	DefaultCallsign string    `json:"defaultCallsign"`
	Frequency       Frequency `json:"frequency"`
	IsPrimary       bool      `json:"isPrimary"`
	IsActive        bool      `json:"isActive"`
	// EramData and StarsData are nil when the position has no such sector
	// data.
	EramData  *EramPositionData  `json:"eramData"`
	StarsData *StarsPositionData `json:"starsData"`
}

type EramPositionData struct {
	SectorID string `json:"sectorId"`
}

type StarsPositionData struct {
	Subset      int      `json:"subset"`
	SectorID    string   `json:"sectorId"`
	AreaID      string   `json:"areaId"`
	AssumedTCPs []string `json:"assumedTcps"`
}

type VatsimData struct {
	CID            string `json:"cid"`
	RealName       string `json:"realName"`
	ControllerInfo string `json:"controllerInfo"`
	// UserRating is the user's highest rating, RequestedRating the one they
	// logged in with.
	UserRating      UserRating         `json:"userRating"`
	RequestedRating UserRating         `json:"requestedRating"`
	Callsign        string             `json:"callsign"`
	FacilityType    VatsimFacilityType `json:"facilityType"`
	// PrimaryFrequency is Hz, set to InactiveFrequency when inactive.
	PrimaryFrequency Frequency `json:"primaryFrequency"`
}

// ParseCID converts the string CID the feed sends.
func (v VatsimData) ParseCID() (int, error) {
	cid, err := strconv.Atoi(v.CID)
	if err != nil {
		return 0, fmt.Errorf("vnas: parse vatsim cid %q: %w", v.CID, err)
	}

	return cid, nil
}
