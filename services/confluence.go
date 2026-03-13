package services

import (
	"log"
	"os"
	"sync"

	"github.com/ctreminiom/go-atlassian/confluence"
	"github.com/pkg/errors"
)

func loadConfluenceCredentials() (host, mail, token string) {
	host = os.Getenv("CONFLUENCE_HOST")
	mail = os.Getenv("CONFLUENCE_EMAIL")
	token = os.Getenv("CONFLUENCE_TOKEN")

	if host == "" {
		log.Fatal("CONFLUENCE_HOST is required, please set it in MCP Config")
	}

	// Basic auth is optional if using certificate authentication
	clientCert := os.Getenv("CONFLUENCE_CLIENT_CERT")
	clientKey := os.Getenv("CONFLUENCE_CLIENT_KEY")

	// Check if we have either basic auth or cert auth
	hasBasicAuth := mail != "" && token != ""
	hasCertAuth := clientCert != "" && clientKey != ""

	if !hasBasicAuth && !hasCertAuth {
		log.Fatal("Either CONFLUENCE_EMAIL/CONFLUENCE_TOKEN or CONFLUENCE_CLIENT_CERT/CONFLUENCE_CLIENT_KEY are required")
	}

	return host, mail, token
}

func ConfluenceClient() *confluence.Client {
	return confluenceClientInstance()
}

var confluenceClientInstance = sync.OnceValue[*confluence.Client](func() *confluence.Client {
	host, mail, token := loadConfluenceCredentials()

	// Use the custom HTTP client with certificate authentication
	httpClient := DefaultHttpClient()
	instance, err := confluence.New(httpClient, host)
	if err != nil {
		log.Fatal(errors.WithMessage(err, "failed to create confluence client"))
	}

	// Only set basic auth if credentials are provided
	if mail != "" && token != "" {
		instance.Auth.SetBasicAuth(mail, token)
	}

	return instance
})
