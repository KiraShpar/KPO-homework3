package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func request(ctx context.Context, c *http.Client, name, method, address, contentType string, body io.Reader, result any) error {
	req, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return fmt.Errorf("неверный адрес %s", name)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.Do(req)
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s не ответил вовремя: %w", name, context.DeadlineExceeded)
	}
	if err != nil {
		return fmt.Errorf("%s недоступен", name)
	}
	defer resp.Body.Close()
	decoder := json.NewDecoder(resp.Body)
	if resp.StatusCode >= 300 {
		var failure struct {
			Message string `json:"error"`
		}
		if decoder.Decode(&failure) == nil && failure.Message != "" {
			return fmt.Errorf("%s: %s", name, failure.Message)
		}
		return fmt.Errorf("%s вернул ошибку HTTP %d", name, resp.StatusCode)
	}
	if err := decoder.Decode(result); err != nil {
		return fmt.Errorf("некорректный ответ %s", name)
	}
	return nil
}
