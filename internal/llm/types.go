package llm

type Message struct {
	Role       string // "user", "assistant", "system", "tool"
	Content    string
	ToolCalls  []ToolCall // populated for assistant messages that made tool calls
	ToolCallID string     // populated for "tool" role result messages
}

type Tool struct {
	Name        string
	Description string
	Parameters  map[string]ParameterDef
}

type ParameterDef struct {
	Type        string // "string", "number", "integer", "boolean", "array"
	Description string
	Required    bool
	Enum        []string
}

type ToolCall struct {
	ID        string
	Name      string
	Arguments map[string]interface{}
}

type Choice struct {
	Message      Message
	ToolCalls    []ToolCall
	FinishReason string // "stop", "tool_calls", "length"
}

type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

type Response struct {
	Choices []Choice
	Usage   Usage
	Error   error
}
