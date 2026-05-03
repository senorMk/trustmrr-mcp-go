package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/penjani/trustmrr-mcp-go/client"
)

func Register(s *server.MCPServer, apiKey string) {
	c := client.New(apiKey)

	s.AddTool(listStartupsTool(), listStartupsHandler(c))
	s.AddTool(getStartupTool(), getStartupHandler(c))
}

func listStartupsTool() mcp.Tool {
	return mcp.NewTool("list_startups",
		mcp.WithDescription("Search and filter startups listed on TrustMRR. Supports pagination, sorting (by revenue, price, growth, listing date, best-deal), and filtering by category, revenue range, MRR range, growth range, price range, and sale status."),
		mcp.WithNumber("page", mcp.Description("Page number for pagination (starts at 1)")),
		mcp.WithNumber("limit", mcp.Description("Number of results per page (1-50)")),
		mcp.WithString("sort", mcp.Description("Sort order for results"), mcp.Enum("revenue", "price", "growth", "listing_date", "best_deal")),
		mcp.WithBoolean("onSale", mcp.Description("Filter to only startups currently on sale")),
		mcp.WithString("category", mcp.Description("Filter by startup category")),
		mcp.WithString("xHandle", mcp.Description("Filter by X/Twitter handle")),
		mcp.WithNumber("minRevenue", mcp.Description("Minimum revenue filter (USD)")),
		mcp.WithNumber("maxRevenue", mcp.Description("Maximum revenue filter (USD)")),
		mcp.WithNumber("minMrr", mcp.Description("Minimum MRR filter (USD)")),
		mcp.WithNumber("maxMrr", mcp.Description("Maximum MRR filter (USD)")),
		mcp.WithNumber("minGrowth", mcp.Description("Minimum growth percentage filter")),
		mcp.WithNumber("maxGrowth", mcp.Description("Maximum growth percentage filter")),
		mcp.WithNumber("minPrice", mcp.Description("Minimum price filter (USD)")),
		mcp.WithNumber("maxPrice", mcp.Description("Maximum price filter (USD)")),
	)
}

func getStartupTool() mcp.Tool {
	return mcp.NewTool("get_startup",
		mcp.WithDescription("Retrieve full details for a specific startup listed on TrustMRR, including MRR, revenue, growth, pricing, and metadata."),
		mcp.WithString("slug", mcp.Required(), mcp.Description("The URL slug identifier for the startup (e.g. 'my-saas-app')")),
	)
}

func listStartupsHandler(c *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		params := client.ListStartupsParams{}

		if v, ok := args["page"]; ok {
			page := int(v.(float64))
			params.Page = &page
		}
		if v, ok := args["limit"]; ok {
			limit := int(v.(float64))
			params.Limit = &limit
		}
		if v, ok := args["sort"]; ok {
			sort := v.(string)
			params.Sort = &sort
		}
		if v, ok := args["onSale"]; ok {
			onSale := v.(bool)
			params.OnSale = &onSale
		}
		if v, ok := args["category"]; ok {
			category := v.(string)
			params.Category = &category
		}
		if v, ok := args["xHandle"]; ok {
			xHandle := v.(string)
			params.XHandle = &xHandle
		}
		if v, ok := args["minRevenue"]; ok {
			minRevenue := v.(float64)
			params.MinRevenue = &minRevenue
		}
		if v, ok := args["maxRevenue"]; ok {
			maxRevenue := v.(float64)
			params.MaxRevenue = &maxRevenue
		}
		if v, ok := args["minMrr"]; ok {
			minMrr := v.(float64)
			params.MinMrr = &minMrr
		}
		if v, ok := args["maxMrr"]; ok {
			maxMrr := v.(float64)
			params.MaxMrr = &maxMrr
		}
		if v, ok := args["minGrowth"]; ok {
			minGrowth := v.(float64)
			params.MinGrowth = &minGrowth
		}
		if v, ok := args["maxGrowth"]; ok {
			maxGrowth := v.(float64)
			params.MaxGrowth = &maxGrowth
		}
		if v, ok := args["minPrice"]; ok {
			minPrice := v.(float64)
			params.MinPrice = &minPrice
		}
		if v, ok := args["maxPrice"]; ok {
			maxPrice := v.(float64)
			params.MaxPrice = &maxPrice
		}

		result, err := c.ListStartups(params)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to list startups: %v", err)), nil
		}

		return mcp.NewToolResultText(string(result)), nil
	}
}

func getStartupHandler(c *client.Client) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		slug, ok := args["slug"].(string)
		if !ok || slug == "" {
			return mcp.NewToolResultError("slug parameter is required"), nil
		}

		result, err := c.GetStartup(slug)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to get startup details: %v", err)), nil
		}

		pretty, err := json.MarshalIndent(json.RawMessage(result), "", "  ")
		if err != nil {
			return mcp.NewToolResultText(string(result)), nil
		}
		return mcp.NewToolResultText(string(pretty)), nil
	}
}
