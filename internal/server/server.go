package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/peixotoleonardo/workflow/internal/components"
	"github.com/peixotoleonardo/workflow/internal/executor"
	"github.com/peixotoleonardo/workflow/internal/storage"
	"github.com/peixotoleonardo/workflow/internal/workflow"
)

// Server representa o servidor HTTP
type Server struct {
	router           *chi.Mux
	workflowStorage  storage.Storage
	executionStorage storage.ExecutionStorage
	executor         *executor.Executor
	registry         *components.Registry
}

// NewServer cria um novo servidor
func NewServer(
	workflowStorage storage.Storage,
	executionStorage storage.ExecutionStorage,
	executor *executor.Executor,
	registry *components.Registry,
) *Server {
	s := &Server{
		router:           chi.NewRouter(),
		workflowStorage:  workflowStorage,
		executionStorage: executionStorage,
		executor:         executor,
		registry:         registry,
	}

	s.setupRoutes()
	return s
}

// setupRoutes configura todas as rotas
func (s *Server) setupRoutes() {
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)

	// Health check
	s.router.Get("/health", s.healthHandler)

	// Workflow routes
	s.router.Route("/api/workflows", func(r chi.Router) {
		r.Post("/", s.createWorkflowHandler)
		r.Get("/", s.listWorkflowsHandler)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", s.getWorkflowHandler)
			r.Put("/", s.updateWorkflowHandler)
			r.Delete("/", s.deleteWorkflowHandler)
			r.Post("/execute", s.executeWorkflowHandler)
		})
	})

	// Execution routes
	s.router.Route("/api/executions", func(r chi.Router) {
		r.Get("/{id}", s.getExecutionHandler)
		r.Get("/workflow/{workflowId}", s.listExecutionsHandler)
	})

	// Component routes
	s.router.Route("/api/components", func(r chi.Router) {
		r.Get("/", s.listComponentsHandler)
	})
}

// Handler functions

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}

func (s *Server) createWorkflowHandler(w http.ResponseWriter, r *http.Request) {
	var wf workflow.Workflow
	if err := json.NewDecoder(r.Body).Decode(&wf); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	if err := s.workflowStorage.Save(&wf); err != nil {
		http.Error(w, fmt.Sprintf("failed to create workflow: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(wf)
}

func (s *Server) listWorkflowsHandler(w http.ResponseWriter, r *http.Request) {
	workflows, err := s.workflowStorage.List()
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to list workflows: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(workflows)
}

func (s *Server) getWorkflowHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	wf, err := s.workflowStorage.Load(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("workflow not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(wf)
}

func (s *Server) updateWorkflowHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var wf workflow.Workflow
	if err := json.NewDecoder(r.Body).Decode(&wf); err != nil {
		http.Error(w, fmt.Sprintf("invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	wf.ID = id
	if err := s.workflowStorage.Save(&wf); err != nil {
		http.Error(w, fmt.Sprintf("failed to update workflow: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(wf)
}

func (s *Server) deleteWorkflowHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := s.workflowStorage.Delete(id); err != nil {
		http.Error(w, fmt.Sprintf("failed to delete workflow: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) executeWorkflowHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	wf, err := s.workflowStorage.Load(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("workflow not found: %v", err), http.StatusNotFound)
		return
	}

	executionID := fmt.Sprintf("%s-%d", wf.ID, len(wf.Nodes))
	state, err := s.executor.Execute(r.Context(), wf, executionID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to execute workflow: %v", err), http.StatusInternalServerError)
		return
	}

	// Converte resultados para o formato esperado
	resultsMap := make(map[string]interface{})
	for k, v := range state.Results {
		resultsMap[k] = v
	}

	// Salva o log de execução
	log := &storage.ExecutionLog{
		WorkflowID:  state.WorkflowID,
		ExecutionID: state.ExecutionID,
		Status:      string(state.Status),
		Results:     resultsMap,
		StartTime:   state.StartTime,
		EndTime:     state.EndTime,
	}

	if len(state.Errors) > 0 {
		for _, err := range state.Errors {
			log.Error = err.Error()
			break
		}
	}

	s.executionStorage.SaveLog(log)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"executionId": state.ExecutionID,
		"status":      state.Status,
		"results":     resultsMap,
		"errors":      state.Errors,
	})
}

func (s *Server) getExecutionHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	log, err := s.executionStorage.GetLog(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("execution not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(log)
}

func (s *Server) listExecutionsHandler(w http.ResponseWriter, r *http.Request) {
	workflowID := chi.URLParam(r, "workflowId")

	logs, err := s.executionStorage.ListLogs(workflowID)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to list executions: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

func (s *Server) listComponentsHandler(w http.ResponseWriter, r *http.Request) {
	components := s.registry.List()

	result := make([]map[string]interface{}, 0)
	for id, comp := range components {
		result = append(result, map[string]interface{}{
			"id":   id,
			"type": comp.GetType(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// Start inicia o servidor
func (s *Server) Start(addr string) error {
	fmt.Printf("Starting server on %s\n", addr)
	return http.ListenAndServe(addr, s.router)
}

// GetRouter retorna o router para testes
func (s *Server) GetRouter() *chi.Mux {
	return s.router
}
