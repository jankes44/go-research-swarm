package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"go-research-swarm/internal/llm"
	"go-research-swarm/internal/tool"
)

type Agent struct {
	name     string
	provider llm.Provider
	registry *tool.ToolRegistry
	history  []llm.Message
}

type AgentConfig struct {
	Name     string
	Provider llm.Provider
	Registry *tool.ToolRegistry
}

func NewAgent(cfg AgentConfig) *Agent {
	return &Agent{
		name:     cfg.Name,
		provider: cfg.Provider,
		registry: cfg.Registry,
		history:  []llm.Message{},
	}
}

func (a *Agent) Run(ctx context.Context, systemPrompt, userInput string) (string, error) {
	// Initialize history with system and user messages
	a.history = []llm.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userInput},
	}

	// ReAct loop
	for i := 0; i < 20; i++ { // Max 20 iterations to prevent infinite loops
		// Get available tools
		tools := a.getAvailableTools()

		// Call LLM
		resp, err := a.provider.ChatWithTools(ctx, a.history, tools)
		if err != nil {
			return "", fmt.Errorf("LLM error: %w", err)
		}

		if len(resp.Choices) == 0 {
			return "", fmt.Errorf("no response from LLM")
		}

		choice := resp.Choices[0]

		// Add assistant message to history (include tool_calls so OpenAI protocol is satisfied)
		assistantMsg := llm.Message{
			Role:      "assistant",
			Content:   choice.Message.Content,
			ToolCalls: choice.ToolCalls,
		}
		a.history = append(a.history, assistantMsg)

		// Check if we have tool calls
		if len(choice.ToolCalls) > 0 {
			// Execute tools and add each result as a "tool" role message
			for _, tc := range choice.ToolCalls {
				result, err := a.registry.Execute(ctx, tc.Name, tc.Arguments)
				if err != nil {
					result = fmt.Sprintf("Error executing %s: %v", tc.Name, err)
				}
				log.Printf("[%s] Tool call: %s -> %s", a.name, tc.Name, result[:min(100, len(result))])
				a.history = append(a.history, llm.Message{
					Role:       "tool",
					Content:    result,
					ToolCallID: tc.ID,
				})
			}
		} else {
			// No tool calls - agent finished
			return choice.Message.Content, nil
		}
	}

	return "", fmt.Errorf("max iterations reached")
}

func (a *Agent) getAvailableTools() []llm.Tool {
	agentTools := a.registry.All()
	llmTools := make([]llm.Tool, len(agentTools))
	for i, t := range agentTools {
		params := make(map[string]llm.ParameterDef)
		for name, spec := range t.Parameters() {
			params[name] = llm.ParameterDef{
				Type:        spec.Type,
				Description: spec.Description,
				Required:    spec.Required,
				Enum:        spec.Enum,
			}
		}
		llmTools[i] = llm.Tool{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters:  params,
		}
	}
	return llmTools
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Helper to extract string arguments
func getString(args map[string]interface{}, key string) (string, error) {
	val, ok := args[key]
	if !ok {
		return "", fmt.Errorf("missing parameter: %s", key)
	}
	str, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("parameter %s must be string", key)
	}
	return str, nil
}

// Helper to extract struct from JSON string
func parseJSONArg(args map[string]interface{}, key string, v interface{}) error {
	val, ok := args[key]
	if !ok {
		return fmt.Errorf("missing parameter: %s", key)
	}
	str, ok := val.(string)
	if !ok {
		return fmt.Errorf("parameter %s must be string", key)
	}
	return json.Unmarshal([]byte(str), v)
}
