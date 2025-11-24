package boxoffice

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const (
	defaultTimeout = 5 * time.Second
)

// Client 票房 API 客户端
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient 创建新的票房 API 客户端
func NewClient() *Client {
	return &Client{
		baseURL: os.Getenv("BOXOFFICE_URL"),
		apiKey:  os.Getenv("BOXOFFICE_API_KEY"),
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

// BoxOfficeRecord 票房 API 返回的数据结构
type BoxOfficeRecord struct {
	Title       string `json:"title"`
	Distributor string `json:"distributor"`
	ReleaseDate string `json:"releaseDate"`
	Budget      int64  `json:"budget"`
	Revenue     struct {
		Worldwide         int64 `json:"worldwide"`
		OpeningWeekendUSA int64 `json:"openingWeekendUSA"`
	} `json:"revenue"`
	MPARating string `json:"mpaRating"`
}

// GetBoxOffice 根据电影标题获取票房信息
func (c *Client) GetBoxOffice(title string) (*BoxOfficeRecord, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("BOXOFFICE_URL not configured")
	}

	url := fmt.Sprintf("%s/boxoffice?title=%s", c.baseURL, title)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil 
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("box office API returned status %d: %s", resp.StatusCode, string(body))
	}

	var record BoxOfficeRecord
	if err := json.Unmarshal(body, &record); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &record, nil
}
