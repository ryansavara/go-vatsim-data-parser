package vatsim

import (
	"encoding/json"
	"testing"
)

func BenchmarkFeedDecode(b *testing.B) {
	data := []byte(feedJSON)

	b.ReportAllocs()
	b.SetBytes(int64(len(data)))

	for b.Loop() {
		var feed Feed

		err := json.Unmarshal(data, &feed)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseSlurperUser(b *testing.B) {
	data := []byte(slurperATCCSV)

	b.ReportAllocs()

	for b.Loop() {
		_, err := ParseSlurperUser(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}
