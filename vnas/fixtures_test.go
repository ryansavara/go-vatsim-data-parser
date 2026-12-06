package vnas

// Values shared by the tests below.
const (
	testCenterCID      = "1234567"
	testCenterCallsign = "TST_35_CTR"
	testArtccID        = "ZAU"
)

// Synthetic fixture: fake CIDs, generic names and callsigns, 1980 timestamps.
// Shapes match the live controller feed.

const controllersJSON = `{
  "updatedAt": "1980-01-01T00:00:17.5524636Z",
  "controllers": [
    {
      "artccId": "ZAU",
      "primaryFacilityId": "ZAU",
      "primaryPositionId": "01GFKW5Z2GC4E5AR5R8X990Q18",
      "role": "Student",
      "positions": [
        {
          "facilityId": "ZAU",
          "facilityName": "Chicago ARTCC",
          "positionId": "01GFKW5Z2GC4E5AR5R8X990Q18",
          "positionName": "35 BEARZ",
          "positionType": "Artcc",
          "radioName": "Chicago Center",
          "defaultCallsign": "TST_35_CTR",
          "frequency": 134875000,
          "isPrimary": true,
          "isActive": true,
          "eramData": {"sectorId": "35"},
          "starsData": null
        },
        {
          "facilityId": "MKE",
          "facilityName": "Milwaukee ATCT/TRACON",
          "positionId": "01GFQD1G8PJA3ZYYT08CTKA5Y5",
          "positionName": "East Feeder (Combined)",
          "positionShortName": "E FEED",
          "positionType": "Tracon",
          "radioName": "Milwaukee Approach",
          "defaultCallsign": "TST_E_APP",
          "frequency": 118000000,
          "isPrimary": false,
          "isActive": true,
          "eramData": null,
          "starsData": {
            "subset": 1,
            "sectorId": "E",
            "areaId": "01GFQCE9B6A43RSN6V44YVEW6D",
            "assumedTcps": ["1E", "1F", "1M"]
          }
        }
      ],
      "isActive": true,
      "isObserver": false,
      "loginTime": "1980-01-01T00:00:02.6541045Z",
      "vatsimData": {
        "cid": "1234567",
        "realName": "Test Controller One",
        "controllerInfo": "OTS in Progress\r\n",
        "userRating": "Student3",
        "requestedRating": "Student3",
        "callsign": "TST_35_CTR",
        "facilityType": "Center",
        "primaryFrequency": 134875000
      }
    },
    {
      "artccId": "ZLA",
      "primaryFacilityId": "LAX",
      "primaryPositionId": "01G0000000000000000000000A",
      "role": "Observer",
      "positions": [
        {
          "facilityId": "LAX",
          "facilityName": "Los Angeles ATCT/TRACON",
          "positionId": "01G0000000000000000000000A",
          "positionName": "South Final",
          "positionShortName": null,
          "positionType": "Atct",
          "radioName": "Los Angeles Tower",
          "defaultCallsign": "TST_S_TWR",
          "frequency": 120750000,
          "isPrimary": false,
          "isActive": false,
          "eramData": null,
          "starsData": null
        }
      ],
      "isActive": false,
      "isObserver": true,
      "loginTime": "1980-01-01T00:00:00.0000000Z",
      "vatsimData": {
        "cid": "100007",
        "realName": "Test Observer",
        "controllerInfo": "",
        "userRating": "Controller1",
        "requestedRating": "Observer",
        "callsign": "TST_OBS",
        "facilityType": "Observer",
        "primaryFrequency": 199998000
      }
    }
  ]
}`
