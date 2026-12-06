package vatsim

import "strings"

func (f *Feed) PilotByCallsign(callsign string) (*Pilot, bool) {
	for i := range f.Pilots {
		if strings.EqualFold(f.Pilots[i].Callsign, callsign) {
			return &f.Pilots[i], true
		}
	}

	return nil, false
}

func (f *Feed) ControllersByCallsign(callsign string) []Controller {
	var out []Controller

	for i := range f.Controllers {
		if strings.EqualFold(f.Controllers[i].Callsign, callsign) {
			out = append(out, f.Controllers[i])
		}
	}

	return out
}

func (f *Feed) ATISByCallsign(callsign string) (*ATIS, bool) {
	for i := range f.ATIS {
		if strings.EqualFold(f.ATIS[i].Callsign, callsign) {
			return &f.ATIS[i], true
		}
	}

	return nil, false
}

func (f *Feed) PrefilesByCallsign(callsign string) []Prefile {
	var out []Prefile

	for i := range f.Prefiles {
		if strings.EqualFold(f.Prefiles[i].Callsign, callsign) {
			out = append(out, f.Prefiles[i])
		}
	}

	return out
}

func (f *Feed) FacilityByID(id int) (Facility, bool) {
	for _, v := range f.Facilities {
		if v.ID == id {
			return v, true
		}
	}

	return Facility{}, false
}

func (f *Feed) RatingByID(id int) (Rating, bool) {
	for _, v := range f.Ratings {
		if v.ID == id {
			return v, true
		}
	}

	return Rating{}, false
}

func (f *Feed) PilotRatingByID(id int) (PilotRating, bool) {
	for _, v := range f.PilotRatings {
		if v.ID == id {
			return v, true
		}
	}

	return PilotRating{}, false
}

func (f *Feed) MilitaryRatingByID(id int) (MilitaryRating, bool) {
	for _, v := range f.MilitaryRatings {
		if v.ID == id {
			return v, true
		}
	}

	return MilitaryRating{}, false
}
