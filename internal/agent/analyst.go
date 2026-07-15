package agent

import (
	"context"
	"fmt"

	"go-research-swarm/internal/llm"
	"go-research-swarm/internal/tool"
)

type Analyst struct {
	*Agent
}

func NewAnalyst(provider llm.Provider, registry *tool.ToolRegistry) *Analyst {
	// Filter tools - only read_file and write_file
	filterRegistry := tool.NewRegistry()
	for _, t := range registry.All() {
		if t.Name() == "read_file" || t.Name() == "write_file" {
			filterRegistry.Register(t)
		}
	}

	return &Analyst{
		Agent: NewAgent(AgentConfig{
			Name:     "Analyst",
			Provider: provider,
			Registry: filterRegistry,
		}),
	}
}

func (a *Analyst) Analyze(ctx context.Context, researchFile string) (string, error) {
	systemPrompt := `You are an analysis agent specialized in processing research data.
Your job is to:
1. Read research files from disk using read_file
2. Analyze the information for patterns, contradictions, and key insights
3. Extract important findings and conclusions
4. Write analysis results to file using write_file

Provide structured analysis with clear sections for:
- Key Findings
- Patterns Identified
- Contradictions or Conflicts
- Critical Insights
- Recommendations`

	userInput := fmt.Sprintf("Please analyze the research data from '%s', identify key patterns and insights, and write your analysis to 'analysis.txt'", researchFile)

	return a.Run(ctx, systemPrompt, userInput)
}
