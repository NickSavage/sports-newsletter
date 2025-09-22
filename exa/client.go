package exa

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

type SearchRequest struct {
	Query             string    `json:"query"`
	NumResults        int       `json:"numResults,omitempty"`
	StartPublishedDate *string  `json:"startPublishedDate,omitempty"`
	EndPublishedDate   *string  `json:"endPublishedDate,omitempty"`
	UseAutoprompt      bool     `json:"useAutoprompt,omitempty"`
	Contents           Contents `json:"contents,omitempty"`
}

type Contents struct {
	Text bool `json:"text,omitempty"`
}

type SearchResponse struct {
	Results []SearchResult `json:"results"`
}

type SearchResult struct {
	Title         string `json:"title"`
	URL           string `json:"url"`
	PublishedDate string `json:"publishedDate"`
	Text          string `json:"text,omitempty"`
	Summary       string `json:"summary,omitempty"`
}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: "https://api.exa.ai",
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Search(req SearchRequest) (*SearchResponse, error) {
	url := fmt.Sprintf("%s/search", c.baseURL)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var searchResp SearchResponse
	if err := json.Unmarshal(body, &searchResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &searchResp, nil
}

func (c *Client) SearchBlueJaysNews(date time.Time) (*SearchResponse, error) {
	startDate := date.AddDate(0, 0, -2).Format("2006-01-02")
	endDate := date.Format("2006-01-02")

	req := SearchRequest{
		Query:              "Toronto Blue Jays baseball news scores games",
		NumResults:         10,
		StartPublishedDate: &startDate,
		EndPublishedDate:   &endDate,
		UseAutoprompt:      true,
		Contents: Contents{
			Text: true,
		},
	}

	return c.Search(req)
}

func (c *Client) SearchALEastNews(date time.Time) (*SearchResponse, error) {
	startDate := date.AddDate(0, 0, -2).Format("2006-01-02")
	endDate := date.Format("2006-01-02")

	req := SearchRequest{
		Query:              "AL East American League East Yankees Orioles Red Sox Rays standings",
		NumResults:         5,
		StartPublishedDate: &startDate,
		EndPublishedDate:   &endDate,
		UseAutoprompt:      true,
		Contents: Contents{
			Text: true,
		},
	}

	return c.Search(req)
}

func (c *Client) SearchUpcomingSchedule(date time.Time) (*SearchResponse, error) {
	startDate := date.Format("2006-01-02")
	endDate := date.AddDate(0, 0, 7).Format("2006-01-02")

	req := SearchRequest{
		Query:              "Toronto Blue Jays upcoming schedule games today tomorrow this week",
		NumResults:         8,
		StartPublishedDate: &startDate,
		EndPublishedDate:   &endDate,
		UseAutoprompt:      true,
		Contents: Contents{
			Text: true,
		},
	}

	return c.Search(req)
}

func (c *Client) SearchGameResults(date time.Time) (*SearchResponse, error) {
	startDate := date.AddDate(0, 0, -7).Format("2006-01-02")
	endDate := date.AddDate(0, 0, -1).Format("2006-01-02")

	req := SearchRequest{
		Query:              "Toronto Blue Jays game results scores last week yesterday final score",
		NumResults:         8,
		StartPublishedDate: &startDate,
		EndPublishedDate:   &endDate,
		UseAutoprompt:      true,
		Contents: Contents{
			Text: true,
		},
	}

	return c.Search(req)
}