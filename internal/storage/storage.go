package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/peixotoleonardo/workflow/internal/workflow"
)

// Storage interface define operações de armazenamento
type Storage interface {
	Save(wf *workflow.Workflow) error
	Load(id string) (*workflow.Workflow, error)
	Delete(id string) error
	List() ([]*workflow.Workflow, error)
}

// FileStorage implementa Storage usando arquivos JSON
type FileStorage struct {
	basePath string
	mu       sync.RWMutex
}

// NewFileStorage cria um novo storage baseado em arquivos
func NewFileStorage(basePath string) (*FileStorage, error) {
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	return &FileStorage{
		basePath: basePath,
	}, nil
}

// Save persiste um workflow em arquivo
func (fs *FileStorage) Save(wf *workflow.Workflow) error {
	if err := wf.Validate(); err != nil {
		return fmt.Errorf("invalid workflow: %w", err)
	}

	fs.mu.Lock()
	defer fs.mu.Unlock()

	filePath := filepath.Join(fs.basePath, fmt.Sprintf("%s.json", wf.ID))

	data, err := json.MarshalIndent(wf, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal workflow: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write workflow file: %w", err)
	}

	return nil
}

// Load carrega um workflow do arquivo
func (fs *FileStorage) Load(id string) (*workflow.Workflow, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	filePath := filepath.Join(fs.basePath, fmt.Sprintf("%s.json", id))

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("workflow not found: %s", id)
		}
		return nil, fmt.Errorf("failed to read workflow file: %w", err)
	}

	var wf workflow.Workflow
	if err := json.Unmarshal(data, &wf); err != nil {
		return nil, fmt.Errorf("failed to unmarshal workflow: %w", err)
	}

	return &wf, nil
}

// Delete remove um workflow
func (fs *FileStorage) Delete(id string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	filePath := filepath.Join(fs.basePath, fmt.Sprintf("%s.json", id))

	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return errors.New("workflow not found")
		}
		return fmt.Errorf("failed to delete workflow: %w", err)
	}

	return nil
}

// List retorna todos os workflows
func (fs *FileStorage) List() ([]*workflow.Workflow, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	var workflows []*workflow.Workflow

	entries, err := os.ReadDir(fs.basePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read storage directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		filePath := filepath.Join(fs.basePath, entry.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		var wf workflow.Workflow
		if err := json.Unmarshal(data, &wf); err != nil {
			continue
		}

		workflows = append(workflows, &wf)
	}

	return workflows, nil
}

// ExecutionLog persiste logs de execução
type ExecutionLog struct {
	WorkflowID  string                 `json:"workflowId"`
	ExecutionID string                 `json:"executionId"`
	Status      string                 `json:"status"`
	Results     map[string]interface{} `json:"results,omitempty"`
	Error       string                 `json:"error,omitempty"`
	StartTime   string                 `json:"startTime"`
	EndTime     string                 `json:"endTime,omitempty"`
}

// ExecutionStorage interface para armazenar logs de execução
type ExecutionStorage interface {
	SaveLog(log *ExecutionLog) error
	GetLog(executionID string) (*ExecutionLog, error)
	ListLogs(workflowID string) ([]*ExecutionLog, error)
}

// FileExecutionStorage implementa ExecutionStorage usando arquivos
type FileExecutionStorage struct {
	basePath string
	mu       sync.RWMutex
}

// NewFileExecutionStorage cria um novo storage de execução
func NewFileExecutionStorage(basePath string) (*FileExecutionStorage, error) {
	logsPath := filepath.Join(basePath, "executions")
	if err := os.MkdirAll(logsPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create execution storage directory: %w", err)
	}

	return &FileExecutionStorage{
		basePath: logsPath,
	}, nil
}

// SaveLog persiste um log de execução
func (fes *FileExecutionStorage) SaveLog(log *ExecutionLog) error {
	fes.mu.Lock()
	defer fes.mu.Unlock()

	workflowPath := filepath.Join(fes.basePath, log.WorkflowID)
	if err := os.MkdirAll(workflowPath, 0755); err != nil {
		return fmt.Errorf("failed to create workflow directory: %w", err)
	}

	filePath := filepath.Join(workflowPath, fmt.Sprintf("%s.json", log.ExecutionID))

	data, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal execution log: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write execution log: %w", err)
	}

	return nil
}

// GetLog recupera um log de execução
func (fes *FileExecutionStorage) GetLog(executionID string) (*ExecutionLog, error) {
	fes.mu.RLock()
	defer fes.mu.RUnlock()

	// Procura em todos os diretórios de workflow
	entries, err := os.ReadDir(fes.basePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read storage directory: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		filePath := filepath.Join(fes.basePath, entry.Name(), fmt.Sprintf("%s.json", executionID))
		data, err := os.ReadFile(filePath)
		if err == nil {
			var log ExecutionLog
			if err := json.Unmarshal(data, &log); err == nil {
				return &log, nil
			}
		}
	}

	return nil, errors.New("execution log not found")
}

// ListLogs lista todos os logs de um workflow
func (fes *FileExecutionStorage) ListLogs(workflowID string) ([]*ExecutionLog, error) {
	fes.mu.RLock()
	defer fes.mu.RUnlock()

	var logs []*ExecutionLog

	workflowPath := filepath.Join(fes.basePath, workflowID)
	entries, err := os.ReadDir(workflowPath)
	if err != nil {
		if os.IsNotExist(err) {
			return logs, nil
		}
		return nil, fmt.Errorf("failed to read workflow directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		filePath := filepath.Join(workflowPath, entry.Name())
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		var log ExecutionLog
		if err := json.Unmarshal(data, &log); err != nil {
			continue
		}

		logs = append(logs, &log)
	}

	return logs, nil
}
