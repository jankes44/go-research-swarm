package agent

import (
	"context"
	"fmt"

	"go-research-swarm/internal/llm"
	"go-research-swarm/internal/tool"
)

type Writer struct {
	*Agent
}

func NewWriter(provider llm.Provider, registry *tool.ToolRegistry) *Writer {
	// Filter tools - only read_file and write_file
	filterRegistry := tool.NewRegistry()
	for _, t := range registry.All() {
		if t.Name() == "read_file" || t.Name() == "write_file" {
			filterRegistry.Register(t)
		}
	}

	return &Writer{
		Agent: NewAgent(AgentConfig{
			Name:     "Writer",
			Provider: provider,
			Registry: filterRegistry,
		}),
	}
}

func (w *Writer) WriteReport(ctx context.Context, analysisFile, outputFile string) (string, error) {
	systemPrompt := `You are a professional report writer specializing in synthesizing research and analysis into clear, well-structured documents.
Your job is to:
1. Read analysis from disk using read_file
2. Create a comprehensive, well-formatted Markdown report
3. Write the final report to file using write_file

The report should include:
- Executive Summary
- Introduction
- Key Findings (organized by topic)
- Detailed Analysis
- Conclusions
- References

Use proper Markdown formatting with headers, lists, and emphasis. Make it professional and easy to read.`

	userInput := fmt.Sprintf("Please read the analysis from '%s', synthesize it into a professional Markdown report, and write it to '%s'", analysisFile, outputFile)

	return w.Run(ctx, systemPrompt, userInput)
}
