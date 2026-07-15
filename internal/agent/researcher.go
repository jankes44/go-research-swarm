package agent

import (
	"context"
	"fmt"

	"go-research-swarm/internal/llm"
	"go-research-swarm/internal/tool"
)

type Researcher struct {
	*Agent
}

func NewResearcher(provider llm.Provider, registry *tool.ToolRegistry) *Researcher {
	// Filter tools - only web_search and fetch_url
	filterRegistry := tool.NewRegistry()
	for _, t := range registry.All() {
		if t.Name() == "web_search" || t.Name() == "fetch_url" {
			filterRegistry.Register(t)
		}
	}

	return &Researcher{
		Agent: NewAgent(AgentConfig{
			Name:     "Researcher",
			Provider: provider,
			Registry: filterRegistry,
		}),
	}
}

func (r *Researcher) ResearchTopic(ctx context.Context, topic string) (string, error) {
	systemPrompt := `You are a research agent specialized in gathering comprehensive information about topics.
Your job is to:
1. Search for relevant information using web_search
2. Fetch detailed content from promising URLs using fetch_url
3. Compile findings into a structured research report

Be thorough and gather information from multiple sources. Focus on factual, verifiable information.
When you have gathered enough information, summarize your findings in a clear, structured format.`

	userInput := fmt.Sprintf("Research the following topic thoroughly and provide a comprehensive report:\n\nTopic: %s\n\nGather information from multiple sources and provide a detailed research report.", topic)

	return r.Run(ctx, systemPrompt, userInput)
}
