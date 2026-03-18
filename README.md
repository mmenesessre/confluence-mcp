# Confluence MCP Server

MCP server for Confluence integration with OpenCode/Claude. Provides tools for searching, reading, and navigating Confluence content with support for client certificate authentication.

## Features

- 🔍 **Search**: Search Confluence content using CQL (Confluence Query Language)
- 📄 **Pages**: Get page content, metadata, and structure
- 🏢 **Spaces**: List and get details about Confluence spaces
- 📊 **Navigation**: Get child pages and page hierarchy
- 🔐 **Certificate Auth**: Built-in support for mTLS/client certificate authentication

## Quick Start

### 1. Build the binary

```bash
cd /Users/mmeneses/Desktop/Repositories/confluence-mcp
go mod download
CGO_ENABLED=0 go build -ldflags="-s -w" -o ./bin/confluence-mcp ./main.go
```

### 2. Configure

```bash
cp .env.example .env
```

Edit `.env` with your certificate paths:

```env
CONFLUENCE_HOST=https://api.collaborate.akamai.com/confluence
CONFLUENCE_CLIENT_CERT=/Users/yourname/.certs/your-cert.pem
CONFLUENCE_CLIENT_KEY=/Users/yourname/.certs/your-key.pem
CONFLUENCE_INSECURE_SKIP_VERIFY=true
```

### 3. Add to OpenCode

Add to `~/.config/opencode/opencode.json`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "confluence": {
      "type": "local",
      "command": ["/Users/yourname/Desktop/Repositories/confluence-mcp/bin/confluence-mcp", "--env", "/Users/yourname/Desktop/Repositories/confluence-mcp/.env"],
      "enabled": true
    }
  }
}
```

Restart OpenCode. You're done!

## Available Tools

### Search
- `confluence_search` - Search using CQL queries

### Pages
- `confluence_get_page` - Get page by ID with content
- `confluence_get_page_children` - Get child pages

### Spaces
- `confluence_list_spaces` - List all accessible spaces
- `confluence_get_space` - Get space details by key

## Authentication

This server supports two authentication methods:

1. **Client Certificate (mTLS)** - Recommended for enterprise deployments
   - Set `CONFLUENCE_CLIENT_CERT` and `CONFLUENCE_CLIENT_KEY`

2. **API Token** - For Atlassian Cloud
   - Set `CONFLUENCE_EMAIL` and `CONFLUENCE_TOKEN`

## CQL Examples

Search for pages in a specific space:
```
type=page and space=DEV
```

Search by title:
```
type=page and title~"API Documentation"
```

Search by creator and date:
```
type=page and creator=currentUser() and created>=now("-7d")
```

## Requirements

- Go 1.23 or later
- Access to a Confluence instance (Cloud or Server/Data Center)
- Valid authentication credentials (API token or client certificates)
