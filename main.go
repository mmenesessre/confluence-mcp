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
			fmt.Printf("⚠️  Warning: Error loading env file %s: %v\n", *envFile, err)
		} else {
			fmt.Printf("✅ Loaded environment variables from %s\n", *envFile)
		}
	}

	// Check authentication configuration
	confluenceHost := os.Getenv("CONFLUENCE_HOST")
	confluenceEmail := os.Getenv("CONFLUENCE_EMAIL")
	confluenceToken := os.Getenv("CONFLUENCE_TOKEN")
	clientCert := os.Getenv("CONFLUENCE_CLIENT_CERT")
	clientKey := os.Getenv("CONFLUENCE_CLIENT_KEY")

	// Determine which authentication method is being used
	usingBasicAuth := confluenceEmail != "" && confluenceToken != ""
	usingCertAuth := clientCert != "" && clientKey != ""

	if confluenceHost == "" {
		fmt.Println("❌ Configuration Error: CONFLUENCE_HOST is required")
		fmt.Println()
		fmt.Println("Please set CONFLUENCE_HOST to your Confluence instance URL")
		os.Exit(1)
	}

	if !usingBasicAuth && !usingCertAuth {
		fmt.Println("❌ Configuration Error: No authentication method configured")
		fmt.Println()
		fmt.Println("You must configure either:")
		fmt.Println()
		fmt.Println("Option 1 - Basic Authentication (API Token):")
		fmt.Println("  CONFLUENCE_EMAIL=your-email@example.com")
		fmt.Println("  CONFLUENCE_TOKEN=your-api-token")
		fmt.Println()
		fmt.Println("Option 2 - Client Certificate Authentication:")
		fmt.Println("  CONFLUENCE_CLIENT_CERT=/path/to/client.crt")
		fmt.Println("  CONFLUENCE_CLIENT_KEY=/path/to/client.key")
		fmt.Println()
		fmt.Println("📋 Setup Instructions:")
		fmt.Println("1. For API token: Get it from https://id.atlassian.com/manage-profile/security/api-tokens")
		fmt.Println("2. For certificates: Contact your Atlassian administrator")
		fmt.Println()
		fmt.Println("Example .env file:")
		fmt.Println("   CONFLUENCE_HOST=https://your-domain.atlassian.net")
		fmt.Println("   # For Basic Auth:")
		fmt.Println("   CONFLUENCE_EMAIL=your-email@example.com")
		fmt.Println("   CONFLUENCE_TOKEN=your-api-token")
		fmt.Println("   # OR for Certificate Auth:")
		fmt.Println("   CONFLUENCE_CLIENT_CERT=/path/to/client.crt")
		fmt.Println("   CONFLUENCE_CLIENT_KEY=/path/to/client.key")
		fmt.Println()
		os.Exit(1)
	}

	fmt.Println("✅ Configuration validated successfully")
	fmt.Printf("🔗 Connected to: %s\n", confluenceHost)

	if usingCertAuth {
		fmt.Println("🔐 Using client certificate authentication")
		fmt.Printf("   Certificate: %s\n", clientCert)
	} else if usingBasicAuth {
		fmt.Println("🔑 Using API token authentication")
		fmt.Printf("   Email: %s\n", confluenceEmail)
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

	fmt.Println()
	fmt.Println("🚀 Starting Confluence MCP Server...")
	fmt.Println()

	if err := server.ServeStdio(mcpServer); err != nil && !isContextCanceled(err) {
		log.Fatalf("❌ Server error: %v", err)
	}
}

// isContextCanceled checks if the error is related to context cancellation
func isContextCanceled(err error) bool {
	if err == nil {
		return false
	}

	// Check if it's directly context.Canceled
	if errors.Is(err, context.Canceled) {
		return true
	}

	// Check if the error message contains context canceled
	errMsg := strings.ToLower(err.Error())
	return strings.Contains(errMsg, "context canceled") ||
		strings.Contains(errMsg, "operation was canceled") ||
		strings.Contains(errMsg, "context deadline exceeded")
}
