package vnas

type PositionType string

const (
	PositionTypeARTCC  PositionType = "Artcc"
	PositionTypeTRACON PositionType = "Tracon"
	PositionTypeATCT   PositionType = "Atct"
)

// Valid reports whether the value is one of the documented position types, so an
// upstream addition is detectable.
func (p PositionType) Valid() bool {
	return p == PositionTypeARTCC || p == PositionTypeTRACON || p == PositionTypeATCT
}

type Role string

const (
	RoleObserver   Role = "Observer"
	RoleController Role = "Controller"
	RoleStudent    Role = "Student"
	RoleInstructor Role = "Instructor"
)

// Valid reports whether the value is one of the documented roles.
func (r Role) Valid() bool {
	switch r {
	case RoleObserver, RoleController, RoleStudent, RoleInstructor:
		return true
	}

	return false
}

type UserRating string

const (
	UserRatingObserver      UserRating = "Observer"
	UserRatingStudent1      UserRating = "Student1"
	UserRatingStudent2      UserRating = "Student2"
	UserRatingStudent3      UserRating = "Student3"
	UserRatingController1   UserRating = "Controller1"
	UserRatingController2   UserRating = "Controller2"
	UserRatingController3   UserRating = "Controller3"
	UserRatingInstructor1   UserRating = "Instructor1"
	UserRatingInstructor2   UserRating = "Instructor2"
	UserRatingInstructor3   UserRating = "Instructor3"
	UserRatingSupervisor    UserRating = "Supervisor"
	UserRatingAdministrator UserRating = "Administrator"
)

// Valid reports whether the value is one of the documented ratings.
func (u UserRating) Valid() bool {
	switch u {
	case UserRatingObserver,
		UserRatingStudent1, UserRatingStudent2, UserRatingStudent3,
		UserRatingController1, UserRatingController2, UserRatingController3,
		UserRatingInstructor1, UserRatingInstructor2, UserRatingInstructor3,
		UserRatingSupervisor, UserRatingAdministrator:
		return true
	}

	return false
}

type VatsimFacilityType string

const (
	VatsimFacilityObserver             VatsimFacilityType = "Observer"
	VatsimFacilityFlightServiceStation VatsimFacilityType = "FlightServiceStation"
	VatsimFacilityClearanceDelivery    VatsimFacilityType = "ClearanceDelivery"
	VatsimFacilityGround               VatsimFacilityType = "Ground"
	VatsimFacilityTower                VatsimFacilityType = "Tower"
	VatsimFacilityApproachDeparture    VatsimFacilityType = "ApproachDeparture"
	VatsimFacilityCenter               VatsimFacilityType = "Center"
)

// Valid reports whether the value is one of the documented facility types.
func (f VatsimFacilityType) Valid() bool {
	switch f {
	case VatsimFacilityObserver,
		VatsimFacilityFlightServiceStation,
		VatsimFacilityClearanceDelivery,
		VatsimFacilityGround,
		VatsimFacilityTower,
		VatsimFacilityApproachDeparture,
		VatsimFacilityCenter:
		return true
	}

	return false
}
