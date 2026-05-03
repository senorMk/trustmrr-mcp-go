package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const baseURL = "https://trustmrr.com/api/v1"

type Client struct {
	apiKey     string
	httpClient *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type ListStartupsParams struct {
	Page       *int     `json:"page,omitempty"`
	Limit      *int     `json:"limit,omitempty"`
	Sort       *string  `json:"sort,omitempty"`
	OnSale     *bool    `json:"onSale,omitempty"`
	Category   *string  `json:"category,omitempty"`
	XHandle    *string  `json:"xHandle,omitempty"`
	MinRevenue *float64 `json:"minRevenue,omitempty"`
	MaxRevenue *float64 `json:"maxRevenue,omitempty"`
	MinMrr     *float64 `json:"minMrr,omitempty"`
	MaxMrr     *float64 `json:"maxMrr,omitempty"`
	MinGrowth  *float64 `json:"minGrowth,omitempty"`
	MaxGrowth  *float64 `json:"maxGrowth,omitempty"`
	MinPrice   *float64 `json:"minPrice,omitempty"`
	MaxPrice   *float64 `json:"maxPrice,omitempty"`
}

func (c *Client) ListStartups(params ListStartupsParams) (json.RawMessage, error) {
	q := url.Values{}
	if params.Page != nil {
		q.Set("page", strconv.Itoa(*params.Page))
	}
	if params.Limit != nil {
		q.Set("limit", strconv.Itoa(*params.Limit))
	}
	if params.Sort != nil {
		q.Set("sort", *params.Sort)
	}
	if params.OnSale != nil {
		q.Set("onSale", strconv.FormatBool(*params.OnSale))
	}
	if params.Category != nil {
		q.Set("category", *params.Category)
	}
	if params.XHandle != nil {
		q.Set("xHandle", *params.XHandle)
	}
	if params.MinRevenue != nil {
		q.Set("minRevenue", strconv.FormatFloat(*params.MinRevenue, 'f', -1, 64))
	}
	if params.MaxRevenue != nil {
		q.Set("maxRevenue", strconv.FormatFloat(*params.MaxRevenue, 'f', -1, 64))
	}
	if params.MinMrr != nil {
		q.Set("minMrr", strconv.FormatFloat(*params.MinMrr, 'f', -1, 64))
	}
	if params.MaxMrr != nil {
		q.Set("maxMrr", strconv.FormatFloat(*params.MaxMrr, 'f', -1, 64))
	}
	if params.MinGrowth != nil {
		q.Set("minGrowth", strconv.FormatFloat(*params.MinGrowth, 'f', -1, 64))
	}
	if params.MaxGrowth != nil {
		q.Set("maxGrowth", strconv.FormatFloat(*params.MaxGrowth, 'f', -1, 64))
	}
	if params.MinPrice != nil {
		q.Set("minPrice", strconv.FormatFloat(*params.MinPrice, 'f', -1, 64))
	}
	if params.MaxPrice != nil {
		q.Set("maxPrice", strconv.FormatFloat(*params.MaxPrice, 'f', -1, 64))
	}
	return c.get("/startups", q)
}

func (c *Client) GetStartup(slug string) (json.RawMessage, error) {
	return c.get("/startups/"+url.PathEscape(slug), nil)
}

func (c *Client) get(path string, query url.Values) (json.RawMessage, error) {
	u := baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	return json.RawMessage(body), nil
}
