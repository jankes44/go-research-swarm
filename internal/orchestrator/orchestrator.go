package orchestrator

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"go-research-swarm/internal/agent"
	"go-research-swarm/internal/llm"
	"go-research-swarm/internal/tool"
)

type JobStatus string

const (
	StatusPending   JobStatus = "pending"
	StatusResearch  JobStatus = "researching"
	StatusAnalyze   JobStatus = "analyzing"
	StatusWriting   JobStatus = "writing"
	StatusDone      JobStatus = "done"
	StatusError     JobStatus = "error"
)

type Job struct {
	ID              string
	Topic           string
	Status          JobStatus
	CurrentAgent    string
	ProgressPercent int
	Result          string
	Error           string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Orchestrator struct {
	provider      llm.Provider
	registry      *tool.ToolRegistry
	workspaceDir  string
	jobs          map[string]*Job
}

func NewOrchestrator(provider llm.Provider, registry *tool.ToolRegistry, workspaceDir string) *Orchestrator {
	os.MkdirAll(workspaceDir, 0755)
	return &Orchestrator{
		provider:     provider,
		registry:     registry,
		workspaceDir: workspaceDir,
		jobs:         make(map[string]*Job),
	}
}

func (o *Orchestrator) StartResearch(jobID, topic string) (*Job, error) {
	job := &Job{
		ID:        jobID,
		Topic:     topic,
		Status:    StatusResearch,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	o.jobs[jobID] = job

	// Run in goroutine
	go o.runJob(jobID, topic)

	return job, nil
}

func (o *Orchestrator) GetJob(jobID string) (*Job, bool) {
	job, exists := o.jobs[jobID]
	return job, exists
}

func (o *Orchestrator) runJob(jobID, topic string) {
	job := o.jobs[jobID]

	// Create workspace for this job
	jobDir := filepath.Join(o.workspaceDir, jobID)
	os.MkdirAll(jobDir, 0755)

	ctx := context.Background()

	// Phase 1: Research
	job.Status = StatusResearch
	job.CurrentAgent = "Researcher"
	job.ProgressPercent = 10
	job.UpdatedAt = time.Now()
	log.Printf("[Job %s] Starting research phase", jobID)

	researcher := agent.NewResearcher(o.provider, o.registry)
	researchResult, err := researcher.ResearchTopic(ctx, topic)
	if err != nil {
		job.Status = StatusError
		job.Error = fmt.Sprintf("Research failed: %v", err)
		job.UpdatedAt = time.Now()
		log.Printf("[Job %s] Error: %v", jobID, err)
		return
	}

	// Save research results
	researchFile := filepath.Join(jobDir, "research.txt")
	if err := os.WriteFile(researchFile, []byte(researchResult), 0644); err != nil {
		job.Status = StatusError
		job.Error = fmt.Sprintf("Failed to save research: %v", err)
		job.UpdatedAt = time.Now()
		return
	}

	// Phase 2: Analysis
	job.Status = StatusAnalyze
	job.CurrentAgent = "Analyst"
	job.ProgressPercent = 50
	job.UpdatedAt = time.Now()
	log.Printf("[Job %s] Starting analysis phase", jobID)

	// Create a temporary registry for analysis (analysis phase needs to access the workspace files)
	analysisRegistry := tool.NewRegistry()
	fileOps := tool.NewFileOps(jobDir)
	analysisRegistry.Register(tool.NewReadFileTool(fileOps))
	analysisRegistry.Register(tool.NewWriteFileTool(fileOps))

	analyst := agent.NewAnalyst(o.provider, analysisRegistry)
	_, err = analyst.Analyze(ctx, "research.txt")
	if err != nil {
		job.Status = StatusError
		job.Error = fmt.Sprintf("Analysis failed: %v", err)
		job.UpdatedAt = time.Now()
		log.Printf("[Job %s] Analysis error: %v", jobID, err)
		return
	}

	// Phase 3: Writing
	job.Status = StatusWriting
	job.CurrentAgent = "Writer"
	job.ProgressPercent = 75
	job.UpdatedAt = time.Now()
	log.Printf("[Job %s] Starting writing phase", jobID)

	// Create a temporary registry for writing
	writerRegistry := tool.NewRegistry()
	writerRegistry.Register(tool.NewReadFileTool(fileOps))
	writerRegistry.Register(tool.NewWriteFileTool(fileOps))

	writer := agent.NewWriter(o.provider, writerRegistry)
	_, err = writer.WriteReport(ctx, "analysis.txt", "report.md")
	if err != nil {
		job.Status = StatusError
		job.Error = fmt.Sprintf("Writing failed: %v", err)
		job.UpdatedAt = time.Now()
		log.Printf("[Job %s] Writing error: %v", jobID, err)
		return
	}

	// Read the final report
	reportPath := filepath.Join(jobDir, "report.md")
	reportContent, err := os.ReadFile(reportPath)
	if err != nil {
		job.Status = StatusError
		job.Error = fmt.Sprintf("Failed to read report: %v", err)
		job.UpdatedAt = time.Now()
		return
	}

	// Complete
	job.Status = StatusDone
	job.CurrentAgent = ""
	job.ProgressPercent = 100
	job.Result = string(reportContent)
	job.UpdatedAt = time.Now()
	log.Printf("[Job %s] Research complete", jobID)
}
