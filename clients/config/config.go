package config

import "github.com/parnurzeal/gorequest"

type ClientConfig struct {
	baseURL      string
	signatureKey string
}

type IClientConfig interface {
	Client() *gorequest.SuperAgent
	BaseURL() string
	SignatureKey() string
}

type Option func(*ClientConfig)

// Implements IClientConfig methods
func (c *ClientConfig) Client() *gorequest.SuperAgent {
	return gorequest.New().Set("Content-Type", "application/json").Set("Accept", "application/json")
}

func (c *ClientConfig) BaseURL() string {
	return c.baseURL
}

func (c *ClientConfig) SignatureKey() string {
	return c.signatureKey
}

// NewClientConfig creates a new ClientConfig with the provided options
func NewClientConfig(options ...Option) IClientConfig {
	clientConfig := &ClientConfig{}

	for _, option := range options {
		option(clientConfig)
	}

	return clientConfig
}

// WithBaseURL sets the base URL for the client
func WithBaseURL(baseURL string) Option {
	return func(c *ClientConfig) {
		c.baseURL = baseURL
	}
}

// WithSignatureKey sets the signature key for the client
func WithSignatureKey(signatureKey string) Option {
	return func(c *ClientConfig) {
		c.signatureKey = signatureKey
	}
}
