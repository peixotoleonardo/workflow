package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/peixotoleonardo/workflow/internal/components"
	"github.com/peixotoleonardo/workflow/internal/executor"
	"github.com/peixotoleonardo/workflow/internal/server"
	"github.com/peixotoleonardo/workflow/internal/storage"
)

func main() {
	// Configuração de diretórios
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("failed to get home directory: %v", err)
	}

	dataDir := filepath.Join(homeDir, ".workflow")
	workflowsDir := filepath.Join(dataDir, "workflows")
	executionsDir := filepath.Join(dataDir, "executions")

	// Inicializa storage
	workflowStorage, err := storage.NewFileStorage(workflowsDir)
	if err != nil {
		log.Fatalf("failed to initialize workflow storage: %v", err)
	}

	executionStorage, err := storage.NewFileExecutionStorage(executionsDir)
	if err != nil {
		log.Fatalf("failed to initialize execution storage: %v", err)
	}

	// Inicializa registry de componentes
	registry := components.NewRegistry()

	// Registra componentes built-in
	registerBuiltinComponents(registry)

	// Inicializa executor
	exec := executor.NewExecutor(registry)

	// Inicializa e inicia servidor
	srv := server.NewServer(workflowStorage, executionStorage, exec, registry)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	if err := srv.Start(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

// registerBuiltinComponents registra os componentes padrão
func registerBuiltinComponents(registry *components.Registry) {
	// Input component
	registry.Register("input", components.NewInputComponent("input", map[string]interface{}{}))

	// Output component
	registry.Register("output", components.NewOutputComponent("output"))

	// Passthrough processor (cópia simples de entrada para saída)
	registry.Register("passthrough", components.NewProcessorComponent("passthrough", func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
		return input, nil
	}))
}
