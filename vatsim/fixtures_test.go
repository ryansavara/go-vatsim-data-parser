package vatsim

// Values shared by the tests below.
const (
	testPilotCID           = 1234567
	testPilotCallsign      = "TST100"
	testControllerCID      = 100003
	testControllerCallsign = "TST_APP"
	testTowerCallsign      = "TST_TWR"
	testATISCallsign       = "TST_ATIS"
	testPrefileCallsign    = "TST300"
)

// All fixtures below are synthetic: fake CIDs, generic names and callsigns,
// fake airports and 1980 timestamps. Shapes and edge cases match live
// responses.

const feedJSON = `{
  "general": {
    "version": 3,
    "reload": 1,
    "update": "19800101000003",
    "update_timestamp": "1980-01-01T00:00:03.0952398Z",
    "connected_clients": 2441,
    "unique_users": 2274
  },
  "pilots": [
    {
      "cid": 1234567,
      "name": "Test Pilot One",
      "callsign": "TST100",
      "server": "GERMANY",
      "pilot_rating": 31,
      "military_rating": 0,
      "latitude": 51.47000,
      "longitude": -0.45000,
      "altitude": 38197,
      "groundspeed": 450,
      "transponder": "2000",
      "heading": 234,
      "qnh_i_hg": 30.07,
      "qnh_mb": 1018,
      "flight_plan": {
        "flight_rules": "I",
        "aircraft": "B77W/H-SDE1E2E3FGHIJ2J3J4J5M1RWXY/LB1D1",
        "aircraft_faa": "H/B77W/L",
        "aircraft_short": "B77W",
        "departure": "AAAA",
        "arrival": "BBBB",
        "alternate": "CCCC",
        "cruise_tas": "486",
        "altitude": "38000",
        "deptime": "1450",
        "enroute_time": "0248",
        "fuel_time": "0417",
        "remarks": "PBN/A1B1C1D1L1O1S2 DOF/800101 REG/TEST123 SEL/ABCD OPR/TEST PER/D RMK/TEST /V/",
        "route": "AAA BBB CCC DDD EEE FFFF1A",
        "revision_id": 2,
        "assigned_transponder": "2413"
      },
      "logon_time": "1980-01-01T00:00:26.6922982Z",
      "last_updated": "1980-01-01T00:00:00.8755719Z"
    },
    {
      "cid": 100002,
      "name": "Test Pilot Two",
      "callsign": "TST200",
      "server": "USA-WEST",
      "pilot_rating": 0,
      "military_rating": 0,
      "latitude": 52.00000,
      "longitude": 1.00000,
      "altitude": 0,
      "groundspeed": 12,
      "transponder": "1200",
      "heading": 90,
      "qnh_i_hg": 29.92,
      "qnh_mb": 1013,
      "flight_plan": null,
      "logon_time": "1980-01-01T00:00:00.0000000Z",
      "last_updated": "1980-01-01T00:00:59.0000000Z"
    }
  ],
  "controllers": [
    {
      "cid": 100003,
      "name": "Test Controller One",
      "callsign": "TST_APP",
      "frequency": "120.600",
      "facility": 5,
      "rating": 5,
      "server": "GERMANY2",
      "visual_range": 150,
      "text_atis": null,
      "last_updated": "1980-01-01T00:00:01.6933976Z",
      "logon_time": "1980-01-01T00:00:45.0688969Z"
    },
    {
      "cid": 100004,
      "name": "Test Controller Two",
      "callsign": "TST_TWR",
      "frequency": "118.500",
      "facility": 4,
      "rating": 7,
      "server": "UK",
      "visual_range": 40,
      "text_atis": ["Test Tower", "Runway 09 in use"],
      "last_updated": "1980-01-01T00:00:01.0000000Z",
      "logon_time": "1980-01-01T00:00:10.0000000Z"
    }
  ],
  "atis": [
    {
      "cid": 100005,
      "name": "Test Controller Three",
      "callsign": "TST_ATIS",
      "frequency": "129.630",
      "facility": 4,
      "rating": 4,
      "server": "GERMANY2",
      "visual_range": 0,
      "atis_code": "P",
      "text_atis": [
        "THIS IS TEST INFORMATION PAPA . TIME 0000 .",
        "WIND 250 DEGREES 5 KNOTS ."
      ],
      "last_updated": "1980-01-01T00:00:46.194209Z",
      "logon_time": "1980-01-01T00:00:30.3042799Z"
    }
  ],
  "servers": [
    {
      "ident": "GERMANY2",
      "hostname_or_ip": "127.0.0.1",
      "location": "Frankfurt, Germany",
      "name": "GERMANY2",
      "clients_connection_allowed": 1,
      "client_connections_allowed": true,
      "is_sweatbox": false
    },
    {
      "ident": "SWEATBOX",
      "hostname_or_ip": "10.0.0.1",
      "location": "The Cloud",
      "name": "SWEATBOX",
      "clients_connection_allowed": 0,
      "client_connections_allowed": false,
      "is_sweatbox": true
    }
  ],
  "prefiles": [
    {
      "cid": 100006,
      "name": "Test Pilot Three",
      "callsign": "TST300",
      "flight_plan": {
        "flight_rules": "I",
        "aircraft": "A321/M-SDE3FGHIRWY/LB1",
        "aircraft_faa": "A321/L",
        "aircraft_short": "A321",
        "departure": "AAAA",
        "arrival": "BBBB",
        "alternate": "CCCC",
        "cruise_tas": "447",
        "altitude": "35000",
        "deptime": "1340",
        "enroute_time": "0140",
        "fuel_time": "0326",
        "remarks": "PBN/A1B1C1D1O1S1 DOF/800101 REG/TEST123",
        "route": "AAA BBB CCC",
        "revision_id": 1,
        "assigned_transponder": "2413"
      },
      "last_updated": "1980-01-01T00:00:32.1894769Z"
    }
  ],
  "facilities": [
    {"id": 0, "short": "OBS", "long": "Observer"},
    {"id": 1, "short": "FSS", "long": "Flight Service Station"},
    {"id": 2, "short": "DEL", "long": "Clearance Delivery"},
    {"id": 3, "short": "GND", "long": "Ground"},
    {"id": 4, "short": "TWR", "long": "Tower"},
    {"id": 5, "short": "APP", "long": "Approach/Departure"},
    {"id": 6, "short": "CTR", "long": "Enroute"}
  ],
  "ratings": [
    {"id": -1, "short": "INAC", "long": "Inactive"},
    {"id": 0, "short": "SUS", "long": "Suspended"},
    {"id": 1, "short": "OBS", "long": "Observer"},
    {"id": 2, "short": "S1", "long": "Tower Trainee"},
    {"id": 3, "short": "S2", "long": "Tower Controller"},
    {"id": 4, "short": "S3", "long": "Senior Student"},
    {"id": 5, "short": "C1", "long": "Enroute Controller"},
    {"id": 6, "short": "C2", "long": "Controller 2 (not in use)"},
    {"id": 7, "short": "C3", "long": "Senior Controller"},
    {"id": 8, "short": "I1", "long": "Instructor"},
    {"id": 9, "short": "I2", "long": "Instructor 2 (not in use)"},
    {"id": 10, "short": "I3", "long": "Senior Instructor"},
    {"id": 11, "short": "SUP", "long": "Supervisor"},
    {"id": 12, "short": "ADM", "long": "Administrator"}
  ],
  "pilot_ratings": [
    {"id": 0, "short_name": "NEW", "long_name": "Basic Member"},
    {"id": 1, "short_name": "PPL", "long_name": "Private Pilot License"},
    {"id": 3, "short_name": "IR", "long_name": "Instrument Rating"},
    {"id": 7, "short_name": "CMEL", "long_name": "Commercial Multi-Engine License"},
    {"id": 15, "short_name": "ATPL", "long_name": "Airline Transport Pilot License"},
    {"id": 31, "short_name": "FI", "long_name": "Flight Instructor"},
    {"id": 63, "short_name": "FE", "long_name": "Flight Examiner"}
  ],
  "military_ratings": [
    {"id": 0, "short_name": "M0", "long_name": "No Military Rating"},
    {"id": 1, "short_name": "M1", "long_name": "Military Pilot License"},
    {"id": 3, "short_name": "M2", "long_name": "Military Instrument Rating"},
    {"id": 7, "short_name": "M3", "long_name": "Military Multi-Engine Rating"},
    {"id": 15, "short_name": "M4", "long_name": "Military Mission Ready Pilot"}
  ]
}`

const slurperATCCSV = `100003,TST_APP,atc,120.600,150,51.10000,0.10000,0,0,0,0,0,0,0,0,
100003,TST_ATIS,atc,126.400,0,51.20000,0.20000,0,0,0,0,0,0,0,0,
100003,TST2_ATIS,atc,128.650,0,51.30000,0.30000,0,0,0,0,0,0,0,0,`

const slurperPilotCSV = `1234567,TST100,pilot,,,51.40000,-0.40000,0,0,0,0,0,0,0,0,`
