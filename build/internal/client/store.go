package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"homework3/build/internal/service"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string, client *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: client}
}

func (c *Client) Size(ctx context.Context, artifactID string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/artifacts/"+url.PathEscape(artifactID), nil)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", service.ErrStoreUnavailable, err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", service.ErrStoreUnavailable, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotFound:
		return 0, service.ErrArtifactNotFound
	case http.StatusOK:
		size, err := io.Copy(io.Discard, resp.Body)
		if err != nil {
			return 0, fmt.Errorf("%w: %w", service.ErrStoreUnavailable, err)
		}
		return size, nil
	default:
		return 0, fmt.Errorf("%w: HTTP %d", service.ErrStoreUnavailable, resp.StatusCode)
	}
}
