package ingest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testGBIFClient(t *testing.T, h http.HandlerFunc) *GBIFClient {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &GBIFClient{User: "u", Password: "p", api: srv.URL, http: srv.Client(), poll: time.Millisecond}
}

func TestGBIFRequest(t *testing.T) {
	predicate, err := json.Marshal(foreignSpecimens())
	if err != nil {
		t.Fatal(err)
	}
	listed := func(status, predicate string, age time.Duration) string {
		return fmt.Sprintf(`{"results":[{"key":"old","status":%q,"created":%q,"request":{"format":"DWCA","predicate":%s}}]}`,
			status, time.Now().Add(-age).Format("2006-01-02T15:04:05.000-07:00"), predicate)
	}
	tests := []struct{ name, list, want string }{
		{"no previous download", `{"results":[]}`, "new"},
		{"recent identical one is reused", listed("SUCCEEDED", string(predicate), time.Hour), "old"},
		{"one still running is reused", listed("RUNNING", string(predicate), time.Hour), "old"},
		{"old one is not reused", listed("SUCCEEDED", string(predicate), 8*24*time.Hour), "new"},
		{"failed one is not reused", listed("KILLED", string(predicate), time.Hour), "new"},
		{"another query is not reused", listed("SUCCEEDED", `{"type":"equals","key":"COUNTRY","value":"BR"}`, time.Hour), "new"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testGBIFClient(t, func(w http.ResponseWriter, r *http.Request) {
				if u, p, _ := r.BasicAuth(); u != "u" || p != "p" {
					t.Errorf("auth = %q/%q", u, p)
				}
				if r.Method == http.MethodGet {
					io.WriteString(w, tt.list)
					return
				}
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, "new")
			})
			if got, err := c.Request(context.Background()); err != nil || got != tt.want {
				t.Errorf("Request = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func TestGBIFWait(t *testing.T) {
	for final, wantErr := range map[string]bool{"SUCCEEDED": false, "FAILED": true, "FILE_ERASED": true} {
		calls := 0
		c := testGBIFClient(t, func(w http.ResponseWriter, _ *http.Request) {
			calls++
			switch calls {
			case 1:
				io.WriteString(w, `{"status":"RUNNING"}`)
			case 2:
				w.WriteHeader(http.StatusBadGateway) // transient
			default:
				fmt.Fprintf(w, `{"key":"k","status":%q}`, final)
			}
		})
		if _, err := c.Wait(context.Background(), "k", func(string) {}); (err != nil) != wantErr {
			t.Errorf("%s: err = %v, want error %v", final, err, wantErr)
		}
	}
}

func TestGBIFBadLoginIsExplained(t *testing.T) {
	c := testGBIFClient(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	if _, err := c.Request(context.Background()); err == nil || !strings.Contains(err.Error(), "GBIF_USER") {
		t.Errorf("err = %v", err)
	}
}

func TestNormalizeGBIFRecordID(t *testing.T) {
	const fallback = "https://www.gbif.org/occurrence/9"
	for id, want := range map[string]string{
		"":                                     fallback,
		"12345":                                fallback,
		"NY-0012-A":                            fallback,
		"urn:catalog:NY:Herb:1":                "urn:catalog:NY:Herb:1",
		"http://data.example.org/K000":         "http://data.example.org/K000",
		"0a1b2c3d-0000-4000-8000-0123456789ab": "0a1b2c3d-0000-4000-8000-0123456789ab",
	} {
		rec := map[string]string{"occurrenceID": id, "gbifID": "9"}
		normalizeGBIFRecord(rec)
		if rec["occurrenceID"] != want {
			t.Errorf("%q became %q, want %q", id, rec["occurrenceID"], want)
		}
	}
}
