package services

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// confluenceTransport is a custom RoundTripper that:
//
//  1. Rewrites URLs to strip the "wiki/" prefix that go-atlassian hardcodes
//     (Akamai's on-prem Confluence uses /rest/api/ not /wiki/rest/api/)
//
//  2. Injects SSO cookies — re-read dynamically on every request so they
//     can be refreshed without restarting the server. Sources (priority order):
//     - CONFLUENCE_COOKIE_FILE: path to a file containing the cookie string
//     - CONFLUENCE_COOKIES: env var with the cookie string
//
//  3. Adds a Personal Access Token if CONFLUENCE_TOKEN is set (useful if the
//     Confluence instance supports PATs for API auth behind the SSO proxy).
type confluenceTransport struct {
	base http.RoundTripper
}

// loadCookies reads the cookie string dynamically on each request.
// Priority: CONFLUENCE_COOKIE_FILE > CONFLUENCE_COOKIES env var.
func (t *confluenceTransport) loadCookies() string {
	// Try cookie file first — allows external scripts to refresh cookies
	if cookieFile := os.Getenv("CONFLUENCE_COOKIE_FILE"); cookieFile != "" {
		data, err := os.ReadFile(cookieFile)
		if err != nil {
			log.Printf("Warning: failed to read cookie file %s: %v", cookieFile, err)
		} else if cookies := strings.TrimSpace(string(data)); cookies != "" {
			return cookies
		}
	}

	// Fall back to env var (static, set at process start)
	return os.Getenv("CONFLUENCE_COOKIES")
}

func (t *confluenceTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Clone to avoid mutating the original request
	req = req.Clone(req.Context())

	// Strip the "wiki/" prefix from the path that go-atlassian adds
	// e.g. /confluence/wiki/rest/api/space -> /confluence/rest/api/space
	if strings.Contains(req.URL.Path, "/wiki/rest/") {
		req.URL.Path = strings.Replace(req.URL.Path, "/wiki/rest/", "/rest/", 1)
		log.Printf("Rewrote URL path to: %s", req.URL.Path)
	}

	// Inject SSO session cookies
	if cookies := t.loadCookies(); cookies != "" {
		if existing := req.Header.Get("Cookie"); existing != "" {
			req.Header.Set("Cookie", existing+"; "+cookies)
		} else {
			req.Header.Set("Cookie", cookies)
		}
	}

	// Inject PAT bearer token for Confluence API auth
	if token := os.Getenv("CONFLUENCE_TOKEN"); token != "" && req.Header.Get("Authorization") == "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	return t.base.RoundTrip(req)
}

var DefaultHttpClient = sync.OnceValue(func() *http.Client {
	transport := &http.Transport{
		// Disable HTTP/2 to avoid protocol issues
		ForceAttemptHTTP2: false,
		// Set timeouts
		TLSHandshakeTimeout: 10 * time.Second,
	}

	// Configure TLS
	tlsConfig := &tls.Config{
		InsecureSkipVerify: os.Getenv("CONFLUENCE_INSECURE_SKIP_VERIFY") == "true",
		Renegotiation:      tls.RenegotiateOnceAsClient,
		MinVersion:         tls.VersionTLS12,
		MaxVersion:         tls.VersionTLS12,
	}

	// Load client certificate
	certFile := os.Getenv("CONFLUENCE_CLIENT_CERT")
	keyFile := os.Getenv("CONFLUENCE_CLIENT_KEY")

	if certFile != "" && keyFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			log.Printf("Warning: Failed to load client certificate: %v", err)
		} else {
			tlsConfig.Certificates = []tls.Certificate{cert}
			log.Printf("Loaded client certificate from %s", certFile)
		}
	}

	// Configure proxy if provided
	if proxyURL := os.Getenv("PROXY_URL"); proxyURL != "" {
		proxy, err := url.Parse(proxyURL)
		if err != nil {
			panic(fmt.Sprintf("Failed to parse PROXY_URL: %v", err))
		}
		transport.Proxy = http.ProxyURL(proxy)
	}

	transport.TLSClientConfig = tlsConfig

	// Wrap with dynamic auth injection (cookies + PAT re-read on each request)
	wrappedTransport := &confluenceTransport{
		base: transport,
	}

	return &http.Client{
		Transport: wrappedTransport,
		Timeout:   30 * time.Second,
	}
})
