package ingest

import "testing"

func TestResolveOccurrenceID(t *testing.T) {
	tests := []struct {
		name, occurrenceID string
		record             map[string]string
		want               string
	}{
		{"published ID is kept", "BR:UEL:1", nil, "BR:UEL:1"},
		{"local number is scoped to the source", "12", nil, "src:12"},
		{"falls back to the catalog number", "", map[string]string{"institutionCode": "UENF", "collectionCode": "UENFMZ", "catalogNumber": "0001"}, "UENF:UENFMZ:0001"},
		{"source stands in for a missing institution", "", map[string]string{"catalogNumber": "MPEG.TEO 01"}, "src:MPEG.TEO 01"},
		{"nothing to identify the record", "", map[string]string{"institutionCode": "UENF"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := map[string]any{}
			if tt.occurrenceID != "" {
				doc["occurrenceID"] = tt.occurrenceID
			}
			if got, ok := resolveID(doc, "occurrenceID", "src", tt.record); got != tt.want || ok != (tt.want != "") {
				t.Errorf("got %q, %v; want %q", got, ok, tt.want)
			}
		})
	}
}
