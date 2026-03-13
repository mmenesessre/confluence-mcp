package services

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

var DefaultHttpClient = sync.OnceValue(func() *http.Client {
	transport := &http.Transport{
		// Disable HTTP/2 to avoid protocol issues
		ForceAttemptHTTP2: false,
		// Set timeouts
		TLSHandshakeTimeout: 10 * time.Second,
	}

	// Configure TLS client config
	tlsConfig := &tls.Config{
		InsecureSkipVerify: os.Getenv("CONFLUENCE_INSECURE_SKIP_VERIFY") == "true",
		// Allow one server-initiated renegotiation for legacy compatibility
		Renegotiation: tls.RenegotiateOnceAsClient,
		// Use TLS 1.2 as minimum
		MinVersion: tls.VersionTLS12,
	}

	// Load client certificate if provided
	certFile := os.Getenv("CONFLUENCE_CLIENT_CERT")
	keyFile := os.Getenv("CONFLUENCE_CLIENT_KEY")

	if certFile != "" && keyFile != "" {
		cert, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			log.Printf("Warning: Failed to load client certificate: %v", err)
		} else {
			tlsConfig.Certificates = []tls.Certificate{cert}
			log.Printf("✅ Loaded client certificate from %s", certFile)
		}
	}

	// Configure proxy if provided
	proxyURL := os.Getenv("PROXY_URL")
	if proxyURL != "" {
		proxy, err := url.Parse(proxyURL)
		if err != nil {
			panic(fmt.Sprintf("Failed to parse PROXY_URL: %v", err))
		}
		transport.Proxy = http.ProxyURL(proxy)
	}

	transport.TLSClientConfig = tlsConfig

	return &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}
})
