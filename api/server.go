package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"go-research-swarm/internal/config"
	"go-research-swarm/internal/llm"
	"go-research-swarm/internal/orchestrator"
	"go-research-swarm/internal/tool"
)

type Server struct {
	orch               *orchestrator.Orchestrator
	port               string
	server             *http.Server
	availableProviders map[string]bool
}

type ResearchRequest struct {
	Topic    string `json:"topic"`
	Provider string `json:"provider,omitempty"`
}

type ResearchResponse struct {
	JobID string `json:"job_id"`
}

type JobStatusResponse struct {
	ID              string `json:"id"`
	Status          string `json:"status"`
	CurrentAgent    string `json:"current_agent"`
	ProgressPercent int    `json:"progress_percent"`
	Result          string `json:"result,omitempty"`
	Error           string `json:"error,omitempty"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

func NewServer(cfg *config.Config, port string) (*Server, error) {
	// Create provider
	var provider llm.Provider
	if cfg.DefaultProvider == "anthropic" {
		provider = llm.NewAnthropicProvider(cfg.AnthropicAPIKey)
	} else {
		provider = llm.NewOpenAIProvider(cfg.OpenAIAPIKey)
	}

	// Create tool registry
	registry := tool.NewRegistry()
	registry.Register(tool.NewWebSearchTool(cfg.WebSearchProvider))
	registry.Register(tool.NewFetchURLTool())
	fileOps := tool.NewFileOps("./workspace")
	registry.Register(tool.NewReadFileTool(fileOps))
	registry.Register(tool.NewWriteFileTool(fileOps))

	orch := orchestrator.NewOrchestrator(provider, registry, "./workspace")

	return &Server{
		orch: orch,
		port: port,
		availableProviders: map[string]bool{
			"openai":    cfg.OpenAIAPIKey != "",
			"anthropic": cfg.AnthropicAPIKey != "",
		},
	}, nil
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	// CORS middleware
	handler := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next.ServeHTTP(w, r)
		})
	}

	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/providers", s.handleProviders)
	mux.HandleFunc("/research", s.handleResearch)
	mux.HandleFunc("/research/", s.handleGetStatus)

	// Serve static web UI
	mux.Handle("/web/", http.StripPrefix("/web/", http.FileServer(http.Dir("./web"))))

	s.server = &http.Server{
		Addr:    ":" + s.port,
		Handler: handler(mux),
	}

	log.Printf("API Server starting on port %s", s.port)
	return s.server.ListenAndServe()
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleProviders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.availableProviders)
}

func (s *Server) handleResearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "POST" {
		s.handleStartResearch(w, r)
		return
	}

	w.WriteHeader(http.StatusMethodNotAllowed)
	json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
}

func (s *Server) handleStartResearch(w http.ResponseWriter, r *http.Request) {
	var req ResearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if req.Topic == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "topic is required"})
		return
	}

	// Generate job ID
	jobID := fmt.Sprintf("job-%d", time.Now().UnixNano())

	// Start research
	_, err := s.orch.StartResearch(jobID, req.Topic)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ResearchResponse{JobID: jobID})
}

func (s *Server) handleGetStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != "GET" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
		return
	}

	jobID := r.URL.Path[len("/research/"):]
	if jobID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "job_id is required"})
		return
	}

	job, exists := s.orch.GetJob(jobID)
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "job not found"})
		return
	}

	resp := JobStatusResponse{
		ID:              job.ID,
		Status:          string(job.Status),
		CurrentAgent:    job.CurrentAgent,
		ProgressPercent: job.ProgressPercent,
		Result:          job.Result,
		Error:           job.Error,
		CreatedAt:       job.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       job.UpdatedAt.Format(time.RFC3339),
	}

	json.NewEncoder(w).Encode(resp)
}
