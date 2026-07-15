package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type OpenAIProvider struct {
	apiKey string
	client *http.Client
}

type openaiMessage struct {
	Role       string           `json:"role"`
	Content    *string          `json:"content"`
	ToolCalls  []openaiToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

type openaiToolCall struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Function openaiFunction `json:"function"`
}

type openaiFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Separate structs for tool definitions (sent in request)
type openaiToolDef struct {
	Type     string            `json:"type"`
	Function openaiToolFuncDef `json:"function"`
}

type openaiToolFuncDef struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Parameters  openaiParameters `json:"parameters"`
}

type openaiParameters struct {
	Type       string                 `json:"type"`
	Properties map[string]interface{} `json:"properties"`
	Required   []string               `json:"required"`
}

type openaiRequest struct {
	Model    string          `json:"model"`
	Messages []openaiMessage `json:"messages"`
	Tools    []openaiToolDef `json:"tools,omitempty"`
	ToolCall string          `json:"tool_choice,omitempty"`
}

type openaiChoice struct {
	Message      openaiMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

type openaiUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type openaiResponse struct {
	Choices []openaiChoice `json:"choices"`
	Usage   openaiUsage    `json:"usage"`
	Error   *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewOpenAIProvider(apiKey string) *OpenAIProvider {
	return &OpenAIProvider{
		apiKey: apiKey,
		client: &http.Client{},
	}
}

func (p *OpenAIProvider) Name() string {
	return "openai"
}

func (p *OpenAIProvider) Chat(ctx context.Context, messages []Message) (*Response, error) {
	return p.ChatWithTools(ctx, messages, nil)
}

func (p *OpenAIProvider) ChatWithTools(ctx context.Context, messages []Message, tools []Tool) (*Response, error) {
	// Convert to OpenAI format
	openaiMsgs := make([]openaiMessage, 0, len(messages))
	for _, msg := range messages {
		m := openaiMessage{
			Role:       msg.Role,
			ToolCallID: msg.ToolCallID,
		}
		// Set content: null only for assistant messages that have tool_calls
		if msg.Role == "assistant" && len(msg.ToolCalls) > 0 && msg.Content == "" {
			m.Content = nil
		} else {
			s := msg.Content
			m.Content = &s
		}
		// Include tool_calls for assistant messages
		if len(msg.ToolCalls) > 0 {
			for _, tc := range msg.ToolCalls {
				argsBytes, _ := json.Marshal(tc.Arguments)
				m.ToolCalls = append(m.ToolCalls, openaiToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: openaiFunction{
						Name:      tc.Name,
						Arguments: string(argsBytes),
					},
				})
			}
		}
		openaiMsgs = append(openaiMsgs, m)
	}

	// Convert tools to proper OpenAI tool definition format
	openaiTools := make([]openaiToolDef, len(tools))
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

		openaiTools[i] = openaiToolDef{
			Type: "function",
			Function: openaiToolFuncDef{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters: openaiParameters{
					Type:       "object",
					Properties: props,
					Required:   required,
				},
			},
		}
	}

	req := openaiRequest{
		Model:    "gpt-4o-mini",
		Messages: openaiMsgs,
		Tools:    openaiTools,
	}

	if len(tools) > 0 {
		req.ToolCall = "auto"
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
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

	var openaiResp openaiResponse
	if err := json.Unmarshal(respBody, &openaiResp); err != nil {
		return nil, err
	}

	if openaiResp.Error != nil {
		return nil, fmt.Errorf("OpenAI error: %s", openaiResp.Error.Message)
	}

	// Convert response
	resp := &Response{
		Choices: []Choice{},
		Usage: Usage{
			PromptTokens:     openaiResp.Usage.PromptTokens,
			CompletionTokens: openaiResp.Usage.CompletionTokens,
			TotalTokens:      openaiResp.Usage.TotalTokens,
		},
	}

	for _, choice := range openaiResp.Choices {
		content := ""
		if choice.Message.Content != nil {
			content = *choice.Message.Content
		}
		c := Choice{
			Message: Message{
				Role:    choice.Message.Role,
				Content: content,
			},
			FinishReason: choice.FinishReason,
		}

		// Convert tool calls
		for _, tc := range choice.Message.ToolCalls {
			args := make(map[string]interface{})
			json.Unmarshal([]byte(tc.Function.Arguments), &args)
			c.ToolCalls = append(c.ToolCalls, ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: args,
			})
		}

		resp.Choices = append(resp.Choices, c)
	}

	return resp, nil
}
