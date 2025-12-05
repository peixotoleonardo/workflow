package executor

import (
	"context"
	"fmt"
	"sync"

	"github.com/peixotoleonardo/workflow/internal/components"
	"github.com/peixotoleonardo/workflow/internal/workflow"
)

// ExecutionState rastreia o estado de execução de um workflow
type ExecutionState struct {
	WorkflowID  string
	ExecutionID string
	Status      ExecutionStatus
	Results     map[string]map[string]interface{} // nodeID -> result
	Errors      map[string]error                  // nodeID -> error
	StartTime   string
	EndTime     string
	mu          sync.RWMutex
}

// ExecutionStatus define o status de execução
type ExecutionStatus string

const (
	StatusRunning   ExecutionStatus = "running"
	StatusCompleted ExecutionStatus = "completed"
	StatusFailed    ExecutionStatus = "failed"
	StatusCancelled ExecutionStatus = "cancelled"
)

// Executor executa workflows
type Executor struct {
	registry *components.Registry
}

// NewExecutor cria um novo executor
func NewExecutor(registry *components.Registry) *Executor {
	return &Executor{
		registry: registry,
	}
}

// Execute executa um workflow completo
func (e *Executor) Execute(ctx context.Context, wf *workflow.Workflow, executionID string) (*ExecutionState, error) {
	if err := wf.Validate(); err != nil {
		return nil, fmt.Errorf("invalid workflow: %w", err)
	}

	state := &ExecutionState{
		WorkflowID:  wf.ID,
		ExecutionID: executionID,
		Status:      StatusRunning,
		Results:     make(map[string]map[string]interface{}),
		Errors:      make(map[string]error),
	}

	// Encontra nós raiz (sem dependências)
	rootNodes := e.findRootNodes(wf)
	if len(rootNodes) == 0 {
		return nil, fmt.Errorf("workflow has no root nodes")
	}

	// Executa o workflow recursivamente
	if err := e.executeNodes(ctx, wf, rootNodes, state); err != nil {
		state.Status = StatusFailed
		return state, err
	}

	state.Status = StatusCompleted
	return state, nil
}

// findRootNodes encontra nós sem dependências
func (e *Executor) findRootNodes(wf *workflow.Workflow) []workflow.Node {
	var roots []workflow.Node

	for _, node := range wf.Nodes {
		upstream := wf.GetUpstreamNodes(node.ID)
		if len(upstream) == 0 {
			roots = append(roots, node)
		}
	}

	return roots
}

// executeNodes executa nós recursivamente
func (e *Executor) executeNodes(ctx context.Context, wf *workflow.Workflow, nodes []workflow.Node, state *ExecutionState) error {
	if len(nodes) == 0 {
		return nil
	}

	// Executa nós em paralelo quando possível
	var wg sync.WaitGroup
	errors := make(chan error, len(nodes))

	for _, node := range nodes {
		wg.Add(1)
		go func(n workflow.Node) {
			defer wg.Done()

			// Coleta entradas de nós upstream
			input := make(map[string]interface{})
			upstreamNodes := wf.GetUpstreamNodes(n.ID)

			for _, upstream := range upstreamNodes {
				if result, ok := state.Results[upstream.ID]; ok {
					input[upstream.ID] = result
				}
			}

			// Executa o nó
			if err := e.executeNode(ctx, n, input, state); err != nil {
				state.mu.Lock()
				state.Errors[n.ID] = err
				state.mu.Unlock()
				errors <- fmt.Errorf("node %s failed: %w", n.ID, err)
			}
		}(node)
	}

	wg.Wait()
	close(errors)

	// Coleta erros
	for err := range errors {
		if err != nil {
			return err
		}
	}

	// Executa próximos nós
	nextNodes := make(map[string]bool)
	for _, node := range nodes {
		for _, downstream := range wf.GetDownstreamNodes(node.ID) {
			nextNodes[downstream.ID] = true
		}
	}

	var nodesToExecute []workflow.Node
	for id := range nextNodes {
		if node := wf.GetNode(id); node != nil {
			// Verifica se todas as dependências foram executadas
			if e.allDependenciesExecuted(wf, id, state) {
				nodesToExecute = append(nodesToExecute, *node)
			}
		}
	}

	if len(nodesToExecute) > 0 {
		return e.executeNodes(ctx, wf, nodesToExecute, state)
	}

	return nil
}

// executeNode executa um nó individual
func (e *Executor) executeNode(ctx context.Context, node workflow.Node, input map[string]interface{}, state *ExecutionState) error {
	comp, exists := e.registry.Get(node.Type)
	if !exists {
		return fmt.Errorf("component type %s not registered", node.Type)
	}

	result, err := comp.Execute(ctx, input)
	if err != nil {
		return err
	}

	state.mu.Lock()
	defer state.mu.Unlock()
	state.Results[node.ID] = result

	return nil
}

// allDependenciesExecuted verifica se todas as dependências de um nó foram executadas
func (e *Executor) allDependenciesExecuted(wf *workflow.Workflow, nodeID string, state *ExecutionState) bool {
	upstreamNodes := wf.GetUpstreamNodes(nodeID)

	state.mu.RLock()
	defer state.mu.RUnlock()

	for _, upstream := range upstreamNodes {
		if _, executed := state.Results[upstream.ID]; !executed {
			return false
		}
	}

	return true
}

// GetExecutionState retorna o estado de execução
func (state *ExecutionState) GetResult(nodeID string) (map[string]interface{}, bool) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	result, ok := state.Results[nodeID]
	return result, ok
}

// GetError retorna um erro de execução
func (state *ExecutionState) GetError(nodeID string) (error, bool) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	err, ok := state.Errors[nodeID]
	return err, ok
}
