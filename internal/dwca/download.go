package dwca

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

func Download(ctx context.Context, rawURL, cacheDir string, timeoutMin int) (string, error) {
	if _, err := url.Parse(rawURL); err != nil {
		return "", fmt.Errorf("invalid URL %q: %w", rawURL, err)
	}

	source := sourceFromURL(rawURL)
	destPath := filepath.Join(cacheDir, source+".zip")

	if err := os.MkdirAll(cacheDir, 0750); err != nil {
		return "", fmt.Errorf("create cache dir: %w", err)
	}

	client := newClient(time.Duration(timeoutMin)*time.Minute)

	var lastErr error
	backoff := []time.Duration{1 * time.Second, 4 * time.Second, 16 * time.Second}

	for attempt := 0; attempt <= len(backoff); attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(backoff[attempt-1]):
			}
		}

		lastErr = tryDownload(ctx, client, rawURL, destPath)
		if lastErr == nil {
			return destPath, nil
		}

		if !isRetryable(lastErr) {
			break
		}
	}

	return "", fmt.Errorf("download failed after retries: %w", lastErr)
}

// newClient returns a client that refuses to connect to non-public addresses:
// source URLs can come from GBIF, where third parties register them. The check
// runs on each resolved address, so it also covers redirects and DNS tricks.
// Only the operator's own proxy, if configured, is exempt.
func newClient(timeout time.Duration) *http.Client {
	var proxies sync.Map // host:port of the proxies in use
	plain := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	guarded := *plain
	guarded.Control = func(_, address string, _ syscall.RawConn) error {
		return rejectNonPublic(address)
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = func(req *http.Request) (*url.URL, error) {
		proxy, err := http.ProxyFromEnvironment(req)
		if proxy != nil {
			proxies.Store(proxyAddress(proxy), true)
		}
		return proxy, err
	}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if _, ok := proxies.Load(address); ok {
			return plain.DialContext(ctx, network, address)
		}
		return guarded.DialContext(ctx, network, address)
	}
	return &http.Client{Timeout: timeout, Transport: transport}
}

func proxyAddress(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = map[string]string{"https": "443", "socks5": "1080", "socks5h": "1080"}[u.Scheme]
		if port == "" {
			port = "80"
		}
	}
	return net.JoinHostPort(u.Hostname(), port)
}

// specialPurpose lists non-public ranges that netip does not classify.
var specialPurpose = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64 and 6to4 embed IPv4 addresses
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"),
}

func rejectNonPublic(address string) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	ip := ap.Addr().Unmap().WithZone("")
	blocked := !ip.IsGlobalUnicast() || ip.IsPrivate()
	for _, p := range specialPurpose {
		blocked = blocked || p.Contains(ip)
	}
	if blocked {
		return fmt.Errorf("blocked non-public address %s", address)
	}
	return nil
}

func tryDownload(ctx context.Context, client *http.Client, rawURL, destPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("server error: %s", resp.Status)
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	tmp := destPath + ".tmp"
	f, err := os.Create(tmp) // #nosec G304 -- path constructed from sanitized source slug, not end-user input
	if err != nil {
		return fmt.Errorf("create tmp file: %w", err)
	}

	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("write download: %w", err)
	}

	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}

	return os.Rename(tmp, destPath)
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "server error") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "i/o timeout") ||
		strings.Contains(msg, "no such host")
}

func sourceFromURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "archive"
	}
	if r := u.Query().Get("r"); r != "" {
		return sanitize(r)
	}
	base := filepath.Base(u.Path)
	if base != "" && base != "." {
		return sanitize(strings.TrimSuffix(base, filepath.Ext(base)))
	}
	return "archive"
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}
