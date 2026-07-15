package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"go-research-swarm/api"
	"go-research-swarm/internal/config"
	"go-research-swarm/internal/llm"
	"go-research-swarm/internal/orchestrator"
	"go-research-swarm/internal/tool"
)

func main() {
	topic := flag.String("topic", "", "Topic to research")
	provider := flag.String("provider", "openai", "LLM provider (openai or anthropic)")
	output := flag.String("output", "", "Output file path")
	apiMode := flag.Bool("api", false, "Run in API server mode")
	apiPort := flag.String("port", "8080", "API server port")
	flag.Parse()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if *apiMode {
		// Run API server
		server, err := api.NewServer(cfg, *apiPort)
		if err != nil {
			log.Fatalf("Failed to create server: %v", err)
		}
		if err := server.Start(); err != nil {
			log.Fatalf("Server error: %v", err)
		}
		return
	}

	// CLI mode
	if *topic == "" {
		flag.PrintDefaults()
		fmt.Println("\nExample: go run ./cmd/swarm --topic \"AI trends 2025\" --provider openai --output report.md")
		os.Exit(1)
	}

	// Override provider from flag
	if *provider != "" {
		cfg.DefaultProvider = *provider
	}

	// Create provider
	var llmProvider llm.Provider
	if cfg.DefaultProvider == "anthropic" {
		llmProvider = llm.NewAnthropicProvider(cfg.AnthropicAPIKey)
	} else {
		llmProvider = llm.NewOpenAIProvider(cfg.OpenAIAPIKey)
	}

	// Create tool registry
	registry := tool.NewRegistry()
	registry.Register(tool.NewWebSearchTool(cfg.WebSearchProvider))
	registry.Register(tool.NewFetchURLTool())
	fileOps := tool.NewFileOps("./workspace")
	registry.Register(tool.NewReadFileTool(fileOps))
	registry.Register(tool.NewWriteFileTool(fileOps))

	// Create orchestrator
	orch := orchestrator.NewOrchestrator(llmProvider, registry, "./workspace")

	// Generate job ID
	jobID := "cli-job"

	// Start research
	log.Printf("Starting research on topic: %s", *topic)
	log.Printf("Using provider: %s", cfg.DefaultProvider)

	_, err = orch.StartResearch(jobID, *topic)
	if err != nil {
		log.Fatalf("Failed to start research: %v", err)
	}

	// Wait for job to complete (poll)
	for {
		job, _ := orch.GetJob(jobID)
		if job.Status == orchestrator.StatusDone {
			fmt.Println("\n=== Research Complete ===")
			fmt.Println(job.Result)

			if *output != "" {
				if err := os.WriteFile(*output, []byte(job.Result), 0644); err != nil {
					log.Printf("Failed to write output file: %v", err)
				} else {
					log.Printf("Report saved to: %s", *output)
				}
			}
			break
		}

		if job.Status == orchestrator.StatusError {
			log.Fatalf("Research failed: %s", job.Error)
		}

		fmt.Printf("Status: %s | Agent: %s | Progress: %d%%\r", job.Status, job.CurrentAgent, job.ProgressPercent)
	}
}
