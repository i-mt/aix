// groq.go

package runner

import (
	"context"
	"github.com/99designs/groq-go"
)

// GroqClient holds the Groq API client.
type GroqClient struct {
	client *groq.Client
}

// NewGroqClient initializes a new Groq API client.
func NewGroqClient(apiKey string) *GroqClient {
	client := groq.NewClient(groq.WithAPIKey(apiKey))
	return &GroqClient{client: client}
}

// ChatCompletion sends a chat completion request to the Groq API.
func (gc *GroqClient) ChatCompletion(ctx context.Context, prompt string) (string, error) {
	response, err := gc.client.Complete(ctx, prompt)
	if err != nil {
		return "", err
	}
	return response.Text, nil
}