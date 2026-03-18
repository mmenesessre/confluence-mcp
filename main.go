package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/mark3labs/mcp-go/server"
	"github.com/mmeneses/confluence-mcp/tools"
)

func main() {
	envFile := flag.String("env", "", "Path to environment file (optional when environment variables are set directly)")
	flag.Parse()

	// Load environment file if specified
	if *envFile != "" {
		if err := godotenv.Load(*envFile); err != nil {
			fmt.Printf("Warning: Error loading env file %s: %v\n", *envFile, err)
		} else {
			fmt.Printf("Loaded environment variables from %s\n", *envFile)
		}
	}

	// Validate configuration
	confluenceHost := os.Getenv("CONFLUENCE_HOST")
	confluenceEmail := os.Getenv("CONFLUENCE_EMAIL")
	confluenceToken := os.Getenv("CONFLUENCE_TOKEN")
	clientCert := os.Getenv("CONFLUENCE_CLIENT_CERT")
	clientKey := os.Getenv("CONFLUENCE_CLIENT_KEY")

	usingBasicAuth := confluenceEmail != "" && confluenceToken != ""
	usingCertAuth := clientCert != "" && clientKey != ""

	if confluenceHost == "" {
		fmt.Println("Configuration Error: CONFLUENCE_HOST is required")
		fmt.Println("  Set CONFLUENCE_HOST to your Confluence instance URL")
		os.Exit(1)
	}

	if !usingBasicAuth && !usingCertAuth {
		fmt.Println("Configuration Error: No authentication method configured")
		fmt.Println("  Option 1 - API Token: CONFLUENCE_EMAIL + CONFLUENCE_TOKEN")
		fmt.Println("  Option 2 - Client Cert: CONFLUENCE_CLIENT_CERT + CONFLUENCE_CLIENT_KEY")
		os.Exit(1)
	}

	fmt.Printf("Host: %s\n", confluenceHost)

	if usingCertAuth {
		fmt.Printf("Auth: client certificate (%s)\n", clientCert)
	} else if usingBasicAuth {
		fmt.Printf("Auth: API token (%s)\n", confluenceEmail)
	}

	if pat := os.Getenv("CONFLUENCE_TOKEN"); pat != "" && !usingBasicAuth {
		fmt.Println("Auth: Personal Access Token configured")
	}

	// Report cookie configuration
	cookieFile := os.Getenv("CONFLUENCE_COOKIE_FILE")
	cookies := os.Getenv("CONFLUENCE_COOKIES")

	switch {
	case cookieFile != "":
		fmt.Printf("Cookies: reading dynamically from %s\n", cookieFile)
	case cookies != "":
		fmt.Println("Cookies: loaded from CONFLUENCE_COOKIES env var")
	case usingCertAuth:
		fmt.Println("Cookies: NONE - EAA/SPX proxy will likely reject requests")
		fmt.Println("  Set CONFLUENCE_COOKIE_FILE or CONFLUENCE_COOKIES")
	}

	mcpServer := server.NewMCPServer(
		"Confluence MCP",
		"1.0.0",
		server.WithLogging(),
		server.WithPromptCapabilities(true),
		server.WithResourceCapabilities(true, true),
	)

	// Register all Confluence tools
	tools.RegisterSearchTool(mcpServer)
	tools.RegisterPageTool(mcpServer)
	tools.RegisterSpaceTool(mcpServer)
	tools.RegisterContentTool(mcpServer)

	fmt.Println("Starting Confluence MCP Server...")

	if err := server.ServeStdio(mcpServer); err != nil && !isContextCanceled(err) {
		log.Fatalf("Server error: %v", err)
	}
}

// isContextCanceled checks if the error is related to context cancellation
func isContextCanceled(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return true
	}
	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "context canceled") ||
		strings.Contains(errMsg, "operation was canceled") ||
		strings.Contains(errMsg, "context deadline exceeded")
}
