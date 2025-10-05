package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type BoxOfficeService struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewBoxOfficeService(baseURL, apiKey string) *BoxOfficeService {
	return &BoxOfficeService{
		baseURL: baseURL,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *BoxOfficeService) GetBoxOfficeData(title string) (*BoxOfficeAPIResponse, error) {
	url := fmt.Sprintf("%s/boxoffice?title=%s", s.baseURL, title)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("X-API-Key", s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("movie not found")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("box office API returned status %d: %s", resp.StatusCode, string(body))
	}

	var boxOfficeResp BoxOfficeAPIResponse
	if err := json.Unmarshal(body, &boxOfficeResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &boxOfficeResp, nil
}

type BoxOfficeAPIResponse struct {
	Title       string `json:"title"`
	Distributor string `json:"distributor"`
	ReleaseDate string `json:"releaseDate"`
	Budget      int64  `json:"budget"`
	Revenue     struct {
		Worldwide            int64 `json:"worldwide"`
		OpeningWeekendUSA    int64 `json:"openingWeekendUSA"`
	} `json:"revenue"`
	MPARating string `json:"mpaRating"`
}

