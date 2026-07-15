package llm

import "context"

type Provider interface {
	// Chat sends a message without tool calling
	Chat(ctx context.Context, messages []Message) (*Response, error)

	// ChatWithTools sends messages and allows tool calling
	ChatWithTools(ctx context.Context, messages []Message, tools []Tool) (*Response, error)

	// Name returns the provider name (e.g., "openai", "anthropic")
	Name() string
}
