// Package collector fetches metrics from configured HTTP endpoints.
package collector

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxMetricsBody = 16 * 1024 * 1024

type Scraper struct {
	client *http.Client
}

func NewScraper(timeout time.Duration) *Scraper {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &Scraper{client: &http.Client{Timeout: timeout}}
}

func (s *Scraper) Scrape(ctx context.Context, target TargetConfig) ([]byte, error) {
	if err := target.Validate(); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Accept", "text/plain; version=0.0.4, application/openmetrics-text; version=1.0.0")
	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request metrics: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("metrics endpoint returned %s", response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxMetricsBody+1))
	if err != nil {
		return nil, fmt.Errorf("read metrics response: %w", err)
	}
	if len(body) > maxMetricsBody {
		return nil, fmt.Errorf("metrics response exceeds %d bytes", maxMetricsBody)
	}
	return body, nil
}
