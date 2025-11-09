package openai

import (
	"Student-Management/config"
	goopenai "github.com/sashabaranov/go-openai"
)

type Client struct {
	raw   *goopenai.Client
	model string
}

func NewClient(apiKey, model string) *Client {
	c := goopenai.NewClient(apiKey)
	return &Client{
		raw:   c,
		model: model,
	}
}

func InitOpenAI(cfg *config.Config) *Client {
	c := goopenai.NewClient(cfg.OpenAIAPIKey)
	return &Client{
		raw:   c,
		model: cfg.OpenAIModel,
	}
}
