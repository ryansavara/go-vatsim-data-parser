package vatsim

import (
	"errors"
	"strings"
	"testing"
)

func TestParseSlurperUserATC(t *testing.T) {
	user, err := ParseSlurperUser([]byte(slurperATCCSV))
	if err != nil {
		t.Fatalf("ParseSlurperUser: %v", err)
	}

	if user.CID != testControllerCID || len(user.Connections) != 3 {
		t.Fatalf("user = %d with %d connections", user.CID, len(user.Connections))
	}

	wantCallsigns := []string{testControllerCallsign, testATISCallsign, "TST2_ATIS"}

	for i, want := range wantCallsigns {
		if user.Connections[i].Callsign != want {
			t.Errorf("connection %d callsign = %q, want %q", i, user.Connections[i].Callsign, want)
		}
	}

	if got := user.Connections[0].Frequency; got != 120.6 {
		t.Errorf("frequency = %v, want 120.6", got)
	}
}

type slurperCase struct {
	name      string
	body      string
	wantErr   error
	wantConns int
	check     func(t *testing.T, user *SlurperUser)
}

func runSlurperCases(t *testing.T, cases []slurperCase) {
	t.Helper()

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			user, err := ParseSlurperUser([]byte(testCase.body))
			if testCase.wantErr != nil {
				if !errors.Is(err, testCase.wantErr) {
					t.Fatalf("error = %v, want %v", err, testCase.wantErr)
				}

				if user != nil {
					t.Errorf("user = %+v, want nil", user)
				}

				return
			}

			if err != nil {
				t.Fatalf("ParseSlurperUser: %v", err)
			}

			if len(user.Connections) != testCase.wantConns {
				t.Fatalf("connections = %d, want %d", len(user.Connections), testCase.wantConns)
			}

			if testCase.check != nil {
				testCase.check(t, user)
			}
		})
	}
}

func checkSecondaryPositions(t *testing.T, user *SlurperUser, want []LatLon) {
	t.Helper()

	got := user.Connections[0].SecondaryPositions
	if len(got) != len(want) {
		t.Fatalf("secondary positions = %+v, want %+v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("secondary[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseSlurperUserValidCases(t *testing.T) {
	runSlurperCases(t, []slurperCase{
		{
			name:      "four secondary positions",
			body:      "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,51.1,-0.2,51.2,-0.3,51.3,-0.4,51.4,-0.5,\n",
			wantConns: 1,
			check: func(t *testing.T, user *SlurperUser) {
				t.Helper()
				checkSecondaryPositions(t, user,
					[]LatLon{{51.1, -0.2}, {51.2, -0.3}, {51.3, -0.4}, {51.4, -0.5}})
			},
		},
		{
			name:      "more than four secondary positions",
			body:      "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,51.1,-0.2,51.2,-0.3,51.3,-0.4,51.4,-0.5,51.5,-0.6,\n",
			wantConns: 1,
			check: func(t *testing.T, user *SlurperUser) {
				t.Helper()

				if got := len(user.Connections[0].SecondaryPositions); got != 5 {
					t.Errorf("secondary positions = %d, want 5", got)
				}
			},
		},
		{
			name:      "zero padded secondary positions are dropped",
			body:      "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,0,0,0,0,0,0,0,0,\n",
			wantConns: 1,
			check: func(t *testing.T, user *SlurperUser) {
				t.Helper()

				if got := user.Connections[0].SecondaryPositions; len(got) != 0 {
					t.Errorf("secondary positions = %+v, want none", got)
				}
			},
		},
		{
			name:      "mixed zero and real secondary positions",
			body:      "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,0,0,51.2,-0.3,0,0,51.4,-0.5,\n",
			wantConns: 1,
			check: func(t *testing.T, user *SlurperUser) {
				t.Helper()
				checkSecondaryPositions(t, user, []LatLon{{51.2, -0.3}, {51.4, -0.5}})
			},
		},
		{
			name:      "missing trailing comma",
			body:      "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614",
			wantConns: 1,
		},
		{
			name:      "blank lines between rows",
			body:      "\n100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,,\n\n100003,TST_ATIS,atc,128.075,0,51.4775,-0.4614,,\n",
			wantConns: 2,
		},
		{
			name:      "unknown facility type is preserved",
			body:      "100003,TST_TWR,supervisor,118.500,40,51.4775,-0.4614,,\n",
			wantConns: 1,
			check: func(t *testing.T, user *SlurperUser) {
				t.Helper()

				if got := user.Connections[0].FacilityType; got != "supervisor" {
					t.Errorf("facility type = %q", got)
				}
			},
		},
		{
			name:      "coordinates on the boundary are accepted",
			body:      "100003,TST_TWR,atc,118.500,40,90,180,-90,-180,\n",
			wantConns: 1,
			check: func(t *testing.T, user *SlurperUser) {
				t.Helper()

				conn := user.Connections[0]
				if conn.Position.Latitude != 90 || conn.Position.Longitude != 180 {
					t.Errorf("position = %+v", conn.Position)
				}

				checkSecondaryPositions(t, user, []LatLon{{Latitude: -90, Longitude: -180}})
			},
		},
		{
			name:      "quoted callsign with a comma",
			body:      "100003,\"TST,TWR\",atc,118.500,40,51.4775,-0.4614,\n",
			wantConns: 1,
			check: func(t *testing.T, user *SlurperUser) {
				t.Helper()

				if got := user.Connections[0].Callsign; got != "TST,TWR" {
					t.Errorf("callsign = %q", got)
				}
			},
		},
	})
}

func TestParseSlurperUserInvalidCases(t *testing.T) {
	runSlurperCases(t, []slurperCase{
		{name: "empty body means offline", body: "", wantErr: ErrUserNotFound},
		{name: "whitespace only", body: "  \n\t\n", wantErr: ErrUserNotFound},
		{name: "too few fields", body: "100003,TST_TWR,atc,118.500\n", wantErr: ErrMalformedConnection},
		{
			name:    "incomplete secondary pair",
			body:    "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,51.1,\n",
			wantErr: ErrMalformedConnection,
		},
		{
			name:    "secondary latitude without longitude field",
			body:    "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,51.1\n",
			wantErr: ErrMalformedConnection,
		},
		{name: "non numeric cid", body: "abc,TST_TWR,atc,118.500,40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "non numeric frequency", body: "100003,TST_TWR,atc,abc,40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{
			name:    "non numeric visual range",
			body:    "100003,TST_TWR,atc,118.500,wide,51.4775,-0.4614,\n",
			wantErr: ErrInvalidValue,
		},
		{name: "non numeric latitude", body: "100003,TST_TWR,atc,118.500,40,north,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "non numeric longitude", body: "100003,TST_TWR,atc,118.500,40,51.4775,east,\n", wantErr: ErrInvalidValue},
		{name: "empty facility type", body: "100003,TST_TWR,,118.500,40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "zero cid", body: "0,TST_TWR,atc,118.500,40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "negative cid", body: "-5,TST_TWR,atc,118.500,40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "empty callsign", body: "100003,,atc,118.500,40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "nan latitude", body: "100003,TST_TWR,atc,118.500,40,NaN,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "infinite latitude", body: "100003,TST_TWR,atc,118.500,40,Inf,-Inf,\n", wantErr: ErrInvalidValue},
		{name: "nan frequency", body: "100003,TST_TWR,atc,NaN,40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "negative frequency", body: "100003,TST_TWR,atc,-118.5,40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "negative visual range", body: "100003,TST_TWR,atc,118.500,-40,51.4775,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "latitude above 90", body: "100003,TST_TWR,atc,118.500,40,90.5,-0.4614,\n", wantErr: ErrInvalidValue},
		{name: "longitude below -180", body: "100003,TST_TWR,atc,118.500,40,51.4775,-180.5,\n", wantErr: ErrInvalidValue},
		{
			name:    "nan secondary latitude",
			body:    "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,NaN,0.1,\n",
			wantErr: ErrInvalidValue,
		},
		{
			name:    "secondary latitude above 90",
			body:    "100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,91,0.1,\n",
			wantErr: ErrInvalidValue,
		},
	})
}

func TestSlurperHelpers(t *testing.T) {
	var nilUser *SlurperUser

	if _, found := nilUser.Primary(); found {
		t.Error("nil user Primary() = true")
	}

	if got := nilUser.ATC(); got != nil {
		t.Errorf("nil user ATC() = %+v", got)
	}

	user, err := ParseSlurperUser([]byte(slurperATCCSV))
	if err != nil {
		t.Fatalf("ParseSlurperUser: %v", err)
	}

	if got := user.ByFacility(SlurperFacilityPilot); got != nil {
		t.Errorf("ByFacility(pilot) = %+v", got)
	}

	if got := len(user.ATC()); got != 3 {
		t.Errorf("ATC() = %d, want 3", got)
	}

	if conn, found := user.Primary(); !found || conn.Callsign != testControllerCallsign {
		t.Errorf("Primary() = %+v, %v", conn, found)
	}
}

func TestSlurperUserNoRows(t *testing.T) {
	_, err := ParseSlurperUser([]byte(",\n,\n"))
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("error = %v, want ErrUserNotFound", err)
	}
}

func TestParseSlurperUserErrorMessages(t *testing.T) {
	_, err := ParseSlurperUser([]byte("100003,TST_TWR,atc,118.500,40,51.4775,-0.4614,51.1,\n"))
	if err == nil {
		t.Fatal("want error")
	}

	msg := err.Error()
	if !strings.Contains(msg, "row 1") || !strings.Contains(msg, "secondary position") {
		t.Errorf("error message %q is not diagnostic", msg)
	}
}
