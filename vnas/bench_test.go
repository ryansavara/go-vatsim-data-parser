package vnas

import (
	"encoding/json"
	"testing"
)

func BenchmarkControllerFeedDecode(b *testing.B) {
	data := []byte(controllersJSON)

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
