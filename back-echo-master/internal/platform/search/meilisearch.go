package search

import (
	"errors"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/config"
)

type Client struct {
	host   string
	apiKey string
}

func NewClient(cfg config.Meilisearch) (*Client, error) {
	if cfg.Host == "" {
		return nil, errors.New("meilisearch: host is empty")
	}

	return &Client{
		host:   cfg.Host,
		apiKey: cfg.APIKey,
	}, nil
}

func (c *Client) Host() string {
	return c.host
}

func (c *Client) APIKey() string {
	return c.apiKey
}
