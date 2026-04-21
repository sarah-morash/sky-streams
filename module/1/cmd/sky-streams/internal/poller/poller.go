package poller

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Service struct {
	url    string
	client *http.Client
}

func New(url string) *Service {
	return &Service{
		url:    url,
		client: &http.Client{},
	}
}

func (s *Service) Start(ctx context.Context, interval time.Duration, out chan<- string) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			data, err := s.fetch()
			if err != nil {
				fmt.Printf("Error fetching data: %v\n", err)
				continue
			}
			out <- data
		}
	}
}

func (s *Service) fetch() (string, error) {
	now := time.Now().UTC()
	start := now.Unix()
	end := now.Add(24 * time.Hour).Unix()

	params := url.Values{}
	params.Add("start", fmt.Sprintf("%d", start))
	params.Add("end", fmt.Sprintf("%d", end))
	params.Add("airport", "YHZ")

	req := fmt.Sprintf("%s?%s", s.url, params.Encode())

	resp, err := s.client.Get(req)

	if err != nil {
		return "", fmt.Errorf("error fetching data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error reading response body: %w", err)
	}

	return string(body), nil
}
