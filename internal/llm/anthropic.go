package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type AnthropicProvider struct {
	apiKey string
	client *http.Client
}

type anthropicMessage struct {
	Role    string                    `json:"role"`
	Content []anthropicContentBlock   `json:"content"`
}

type anthropicContentBlock struct {
	Type        string                    `json:"type"`
	Text        string                    `json:"text,omitempty"`
	ID          string                    `json:"id,omitempty"`
	Name        string                    `json:"name,omitempty"`
	Input       map[string]interface{}    `json:"input,omitempty"`
	ToolUseID   string                    `json:"tool_use_id,omitempty"`
}

type anthropicToolDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema anthropicInputSchema    `json:"input_schema"`
}

type anthropicInputSchema struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties"`
	Required   []string               `json:"required"`
}

type anthropicRequest struct {
	Model    string              `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	Tools    []anthropicToolDef  `json:"tools,omitempty"`
	Messages []anthropicMessage  `json:"messages"`
	System   string              `json:"system,omitempty"`
}

type anthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type anthropicResponse struct {
	Content   []anthropicContentBlock `json:"content"`
	Usage     anthropicUsage          `json:"usage"`
	StopReason string                 `json:"stop_reason"`
	Error     *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	return &AnthropicProvider{
		apiKey: apiKey,
		client: &http.Client{},
	}
}

func (p *AnthropicProvider) Name() string {
	return "anthropic"
}

func (p *AnthropicProvider) Chat(ctx context.Context, messages []Message) (*Response, error) {
	return p.ChatWithTools(ctx, messages, nil)
}

func (p *AnthropicProvider) ChatWithTools(ctx context.Context, messages []Message, tools []Tool) (*Response, error) {
	// Convert to Anthropic format
	anthropicMsgs := make([]anthropicMessage, len(messages))
	for i, msg := range messages {
		content := []anthropicContentBlock{}
		if msg.Content != "" {
			content = append(content, anthropicContentBlock{
				Type: "text",
				Text: msg.Content,
			})
		}
		anthropicMsgs[i] = anthropicMessage{
			Role:    msg.Role,
			Content: content,
		}
	}

	// Convert tools
	anthropicTools := make([]anthropicToolDef, len(tools))
	for i, tool := range tools {
		props := make(map[string]interface{})
		required := []string{}
		for paramName, paramDef := range tool.Parameters {
			props[paramName] = map[string]interface{}{
				"type":        paramDef.Type,
				"description": paramDef.Description,
			}
			if paramDef.Required {
				required = append(required, paramName)
			}
		}

		anthropicTools[i] = anthropicToolDef{
			Name:        tool.Name,
			Description: tool.Description,
			InputSchema: anthropicInputSchema{
				Type:       "object",
				Properties: props,
				Required:   required,
			},
		}
	}

	req := anthropicRequest{
		Model:     "claude-3-5-sonnet-20241022",
		MaxTokens: 4096,
		Messages:  anthropicMsgs,
		Tools:     anthropicTools,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	var anthropicResp anthropicResponse
	if err := json.Unmarshal(respBody, &anthropicResp); err != nil {
		return nil, err
	}

	if anthropicResp.Error != nil {
		return nil, fmt.Errorf("Anthropic error: %s", anthropicResp.Error.Message)
	}

	// Convert response
	resp := &Response{
		Choices: []Choice{},
		Usage: Usage{
			PromptTokens:     anthropicResp.Usage.InputTokens,
			CompletionTokens: anthropicResp.Usage.OutputTokens,
			TotalTokens:      anthropicResp.Usage.InputTokens + anthropicResp.Usage.OutputTokens,
		},
	}

	choice := Choice{
		Message: Message{
			Role:    "assistant",
		},
		FinishReason: anthropicResp.StopReason,
	}

	// Extract text and tool calls
	for _, block := range anthropicResp.Content {
		if block.Type == "text" {
			choice.Message.Content += block.Text
		} else if block.Type == "tool_use" {
			choice.ToolCalls = append(choice.ToolCalls, ToolCall{
				ID:        block.ID,
				Name:      block.Name,
				Arguments: block.Input,
			})
		}
	}

	resp.Choices = append(resp.Choices, choice)
	return resp, nil
}
