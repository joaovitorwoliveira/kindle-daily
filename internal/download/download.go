package download

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const MaxBytes = 10 << 20

type Response struct {
	Body        []byte
	URL         *url.URL
	ContentType string
}

func Get(ctx context.Context, address string) (Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Response{}, err
	}
	req.Header.Set("User-Agent", "kindle-daily/0.1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Response{}, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxBytes+1))
	if err != nil {
		return Response{}, fmt.Errorf("read response: %w", err)
	}
	if len(body) > MaxBytes {
		return Response{}, fmt.Errorf("response is larger than %d bytes", MaxBytes)
	}
	return Response{
		Body:        body,
		URL:         resp.Request.URL,
		ContentType: resp.Header.Get("Content-Type"),
	}, nil
}
