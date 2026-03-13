package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ctreminiom/go-atlassian/pkg/infra/models"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/mmeneses/confluence-mcp/services"
)

func RegisterSearchTool(s *server.MCPServer) {
	tool := mcp.NewTool("confluence_search",
		mcp.WithDescription("Search for Confluence pages, blogs, and other content using CQL (Confluence Query Language)"),
		mcp.WithString("cql",
			mcp.Required(),
			mcp.Description("CQL query string (e.g., 'type=page and space=DEV and title~\"API\"')")),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of results to return (default: 25, max: 100)")),
		mcp.WithString("expand",
			mcp.Description("Comma-separated list of properties to expand (e.g., 'body.view,version,space')")),
	)

	s.AddTool(tool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		cql, _ := request.Params.Arguments["cql"].(string)
		limitFloat, _ := request.Params.Arguments["limit"].(float64)
		expand, _ := request.Params.Arguments["expand"].(string)

		limit := 25
		if limitFloat > 0 {
			limit = int(limitFloat)
			if limit > 100 {
				limit = 100
			}
		}

		client := services.ConfluenceClient()

		expandList := []string{}
		if expand != "" {
			expandList = []string{expand}
		}

		opts := &models.SearchContentOptions{
			Expand: expandList,
			Limit:  limit,
			Start:  0,
		}

		results, response, err := client.Search.Content(ctx, cql, opts)
		if err != nil {
			statusCode := 0
			if response != nil {
				statusCode = response.StatusCode
			}
			return mcp.NewToolResultError(fmt.Sprintf("Failed to search Confluence: %v (HTTP %d)", err, statusCode)), nil
		}

		output, _ := json.MarshalIndent(results, "", "  ")
		return mcp.NewToolResultText(string(output)), nil
	})
}

func RegisterPageTool(s *server.MCPServer) {
	getTool := mcp.NewTool("confluence_get_page",
		mcp.WithDescription("Get a Confluence page by ID with its content and metadata"),
		mcp.WithString("page_id",
			mcp.Required(),
			mcp.Description("The ID of the Confluence page")),
		mcp.WithString("expand",
			mcp.Description("Comma-separated list of properties to expand (e.g., 'body.view,version,space,ancestors')")),
	)

	s.AddTool(getTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pageID, _ := request.Params.Arguments["page_id"].(string)
		expand, _ := request.Params.Arguments["expand"].(string)

		if expand == "" {
			expand = "body.view,version,space"
		}

		client := services.ConfluenceClient()

		expandList := []string{}
		if expand != "" {
			expandList = []string{expand}
		}

		page, response, err := client.Content.Get(ctx, pageID, expandList, 0)
		if err != nil {
			statusCode := 0
			if response != nil {
				statusCode = response.StatusCode
			}
			return mcp.NewToolResultError(fmt.Sprintf("Failed to get page: %v (HTTP %d)", err, statusCode)), nil
		}

		output, _ := json.MarshalIndent(page, "", "  ")
		return mcp.NewToolResultText(string(output)), nil
	})
}

func RegisterSpaceTool(s *server.MCPServer) {
	listTool := mcp.NewTool("confluence_list_spaces",
		mcp.WithDescription("List all Confluence spaces that the user has access to"),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of spaces to return (default: 25, max: 100)")),
	)

	s.AddTool(listTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		limitFloat, _ := request.Params.Arguments["limit"].(float64)

		limit := 25
		if limitFloat > 0 {
			limit = int(limitFloat)
			if limit > 100 {
				limit = 100
			}
		}

		client := services.ConfluenceClient()

		opts := &models.GetSpacesOptionScheme{
			SpaceType: "",
			Status:    "",
			Labels:    []string{},
			Expand:    []string{"description.plain", "homepage"},
		}

		spaces, response, err := client.Space.Gets(ctx, opts, 0, limit)
		if err != nil {
			statusCode := 0
			if response != nil {
				statusCode = response.StatusCode
			}
			return mcp.NewToolResultError(fmt.Sprintf("Failed to list spaces: %v (HTTP %d)", err, statusCode)), nil
		}

		output, _ := json.MarshalIndent(spaces, "", "  ")
		return mcp.NewToolResultText(string(output)), nil
	})

	getTool := mcp.NewTool("confluence_get_space",
		mcp.WithDescription("Get details about a specific Confluence space by key"),
		mcp.WithString("space_key",
			mcp.Required(),
			mcp.Description("The key of the Confluence space (e.g., 'DEV', 'PROD')")),
	)

	s.AddTool(getTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		spaceKey, _ := request.Params.Arguments["space_key"].(string)

		client := services.ConfluenceClient()

		space, response, err := client.Space.Get(ctx, spaceKey, []string{"description.plain,homepage"})
		if err != nil {
			statusCode := 0
			if response != nil {
				statusCode = response.StatusCode
			}
			return mcp.NewToolResultError(fmt.Sprintf("Failed to get space: %v (HTTP %d)", err, statusCode)), nil
		}

		output, _ := json.MarshalIndent(space, "", "  ")
		return mcp.NewToolResultText(string(output)), nil
	})
}

func RegisterContentTool(s *server.MCPServer) {
	tool := mcp.NewTool("confluence_get_page_children",
		mcp.WithDescription("Get child pages of a Confluence page using CQL search"),
		mcp.WithString("page_id",
			mcp.Required(),
			mcp.Description("The ID of the parent Confluence page")),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of children to return (default: 25, max: 100)")),
	)

	s.AddTool(tool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pageID, _ := request.Params.Arguments["page_id"].(string)
		limitFloat, _ := request.Params.Arguments["limit"].(float64)

		limit := 25
		if limitFloat > 0 {
			limit = int(limitFloat)
			if limit > 100 {
				limit = 100
			}
		}

		client := services.ConfluenceClient()

		// Use CQL to find children of the page
		cql := fmt.Sprintf("type=page and parent=%s", pageID)

		opts := &models.SearchContentOptions{
			Expand: []string{"version", "space"},
			Limit:  limit,
			Start:  0,
		}

		children, response, err := client.Search.Content(ctx, cql, opts)
		if err != nil {
			statusCode := 0
			if response != nil {
				statusCode = response.StatusCode
			}
			return mcp.NewToolResultError(fmt.Sprintf("Failed to get page children: %v (HTTP %d)", err, statusCode)), nil
		}

		output, _ := json.MarshalIndent(children, "", "  ")
		return mcp.NewToolResultText(string(output)), nil
	})
}
