package dwca

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDownloadRefusesLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("request reached a loopback server")
	}))
	defer srv.Close()
	_, err := Download(context.Background(), srv.URL+"/archive.do?r=x", t.TempDir(), 1)
	if err == nil || !strings.Contains(err.Error(), "blocked non-public address") {
		t.Errorf("err = %v, want blocked address", err)
	}
}

func TestRejectNonPublic(t *testing.T) {
	for addr, blocked := range map[string]bool{
		"127.0.0.1:80": true, "10.0.0.1:80": true, "192.168.1.1:443": true, "169.254.169.254:80": true,
		"[::1]:80": true, "[fd00::1]:80": true, "0.0.0.0:80": true, "[::ffff:127.0.0.1]:80": true,
		"100.64.0.1:80": true, "198.18.0.1:80": true, "[64:ff9b::7f00:1]:80": true, "[2002:7f00:1::]:80": true, "[fe80::1%eth0]:80": true,
		"8.8.8.8:443": false, "[2001:4860:4860::8888]:443": false,
	} {
		if got := rejectNonPublic(addr) != nil; got != blocked {
			t.Errorf("%s blocked = %v, want %v", addr, got, blocked)
		}
	}
}
