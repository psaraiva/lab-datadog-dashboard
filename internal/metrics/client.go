package metrics

import (
	"fmt"
	"log"
	"time"

	"github.com/DataDog/datadog-go/v5/statsd"
)

type Client struct {
	statsd *statsd.Client
}

func New(addr, env string) (*Client, error) {
	c, err := statsd.New(addr,
		statsd.WithNamespace("golab."),
		statsd.WithTags([]string{
			fmt.Sprintf("env:%s", env),
			"service:lab-datadog-dashboard",
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("creating statsd client: %w", err)
	}
	return &Client{statsd: c}, nil
}

// IncrHTTPRequest increments the counter for HTTP requests received by this service.
func (c *Client) IncrHTTPRequest(statusCode int, method, path string) {
	tags := []string{
		fmt.Sprintf("status_code:%d", statusCode),
		fmt.Sprintf("method:%s", method),
		fmt.Sprintf("path:%s", path),
	}
	if err := c.statsd.Incr("http.request.count", tags, 1); err != nil {
		log.Printf("metrics: http.request.count error: %v", err)
	}
}

// RecordHTTPLatency records the duration of an HTTP request as a timing metric.
func (c *Client) RecordHTTPLatency(duration time.Duration, statusCode int, method, path string) {
	tags := []string{
		fmt.Sprintf("status_code:%d", statusCode),
		fmt.Sprintf("method:%s", method),
		fmt.Sprintf("path:%s", path),
	}
	if err := c.statsd.Timing("http.request.latency", duration, tags, 1); err != nil {
		log.Printf("metrics: http.request.latency error: %v", err)
	}
}

// IncrExternalAPIRequest increments the counter for calls made to the external API.
func (c *Client) IncrExternalAPIRequest(statusCode int) {
	tags := []string{
		fmt.Sprintf("status_code:%d", statusCode),
	}
	if err := c.statsd.Incr("external.api.request.count", tags, 1); err != nil {
		log.Printf("metrics: external.api.request.count error: %v", err)
	}
}

func (c *Client) Close() error {
	return c.statsd.Close()
}
