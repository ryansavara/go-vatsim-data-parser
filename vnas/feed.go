package vnas

import "strings"

func (f *Feed) ControllerByCID(cid string) (*Controller, bool) {
	for i := range f.Controllers {
		if f.Controllers[i].VatsimData.CID == cid {
			return &f.Controllers[i], true
		}
	}

	return nil, false
}

// ControllerByCallsign matches VatsimData.Callsign, not
// Position.DefaultCallsign.
func (f *Feed) ControllerByCallsign(callsign string) (*Controller, bool) {
	for i := range f.Controllers {
		if strings.EqualFold(f.Controllers[i].VatsimData.Callsign, callsign) {
			return &f.Controllers[i], true
		}
	}

	return nil, false
}

func (f *Feed) ControllersByArtcc(artccID string) []Controller {
	var out []Controller

	for _, c := range f.Controllers {
		if strings.EqualFold(c.ArtccID, artccID) {
			out = append(out, c)
		}
	}

	return out
}

func (c *Controller) PositionByID(positionID string) (*Position, bool) {
	for i := range c.Positions {
		if c.Positions[i].PositionID == positionID {
			return &c.Positions[i], true
		}
	}

	return nil, false
}

// PrimaryPosition returns the position flagged primary, falling back to
// PrimaryPositionID.
func (c *Controller) PrimaryPosition() (*Position, bool) {
	for i := range c.Positions {
		if c.Positions[i].IsPrimary {
			return &c.Positions[i], true
		}
	}

	return c.PositionByID(c.PrimaryPositionID)
}
