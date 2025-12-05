# Workflow Engine - n8n-like in Go

Um motor de workflow similar ao [n8n](https://n8n.io/) desenvolvido em Go com arquitetura modular e extensível.

## 🏗️ Arquitetura

```
┌─────────────────────────────────────────────────────────────┐
│                    HTTP Server (chi)                         │
│  GET /api/workflows, POST /api/workflows/{id}/execute, etc   │
└──────────────────────┬──────────────────────────────────────┘
                       │
┌──────────────────────▼──────────────────────────────────────┐
│                    Executor Engine                           │
│  - Resolve Dependencies                                      │
│  - Parallel Execution                                        │
│  - State Management                                          │
└──────────────────────┬──────────────────────────────────────┘
                       │
┌──────────────────────▼──────────────────────────────────────┐
│            Component Registry & Execution                    │
│  - Input, Output, Processor, Trigger Components              │
│  - Component Interface: Execute(ctx, input)                  │
└──────────────────────┬──────────────────────────────────────┘
                       │
┌──────────────────────▼──────────────────────────────────────┐
│                    Storage Layer                             │
│  - File Storage (JSON)                                       │
│  - Execution Logs                                            │
└─────────────────────────────────────────────────────────────┘
```

## 📦 Estrutura de Pastas

```
workflow/
├── cmd/
│   └── worker/
│       └── main.go                  # Entry point
├── internal/
│   ├── components/
│   │   └── component.go            # Component interface e tipos base
│   ├── workflow/
│   │   └── workflow.go             # DAG, Nodes, Edges
│   ├── executor/
│   │   └── executor.go             # Orquestrador de execução
│   ├── storage/
│   │   └── storage.go              # Persistência de workflows e logs
│   └── server/
│       └── server.go               # HTTP API (chi router)
├── go.mod
├── go.sum
└── README.md
```

## 🚀 Começando

### Instalação

```bash
git clone https://github.com/peixotoleonardo/workflow.git
cd workflow
go mod download
go build -o bin/worker ./cmd/worker/
```

### Executar o servidor

```bash
./bin/worker
```

O servidor vai iniciar em `http://localhost:8080`

## 📚 API Endpoints

### Health Check
```bash
GET /health
```

### Workflows

**Criar workflow:**
```bash
POST /api/workflows
Content-Type: application/json

{
  "id": "workflow-1",
  "name": "Meu Workflow",
  "description": "Descrição do workflow",
  "version": 1,
  "active": true,
  "nodes": [
    {
      "id": "node-1",
      "type": "input",
      "config": {},
      "position": { "x": 0, "y": 0 }
    },
    {
      "id": "node-2",
      "type": "processor",
      "config": {},
      "position": { "x": 200, "y": 0 }
    },
    {
      "id": "node-3",
      "type": "output",
      "config": {},
      "position": { "x": 400, "y": 0 }
    }
  ],
  "edges": [
    {
      "id": "edge-1",
      "source": "node-1",
      "target": "node-2",
      "sourceHandle": "out",
      "targetHandle": "in"
    },
    {
      "id": "edge-2",
      "source": "node-2",
      "target": "node-3",
      "sourceHandle": "out",
      "targetHandle": "in"
    }
  ]
}
```

**Listar workflows:**
```bash
GET /api/workflows
```

**Obter workflow específico:**
```bash
GET /api/workflows/{id}
```

**Atualizar workflow:**
```bash
PUT /api/workflows/{id}
Content-Type: application/json

{ /* workflow data */ }
```

**Deletar workflow:**
```bash
DELETE /api/workflows/{id}
```

**Executar workflow:**
```bash
POST /api/workflows/{id}/execute
```

### Executions

**Obter execução específica:**
```bash
GET /api/executions/{executionId}
```

**Listar execuções de um workflow:**
```bash
GET /api/executions/workflow/{workflowId}
```

### Components

**Listar componentes disponíveis:**
```bash
GET /api/components
```

## 🔧 Componentes Built-in

- **Input**: Ponto de entrada de dados
- **Output**: Ponto de saída de dados
- **Passthrough**: Processador que copia entrada para saída

## 🏗️ Extensão - Criando Novos Componentes

```go
import (
    "context"
    "github.com/peixotoleonardo/workflow/internal/components"
)

// Criar um novo processador
myProcessor := components.NewProcessorComponent(
    "my-processor",
    func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
        // Sua lógica aqui
        return input, nil
    },
)

// Registrar no registry
registry.Register("my-processor", myProcessor)
```

## 📝 Tipos de Dados

### Workflow
```go
type Workflow struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description,omitempty"`
    Version     int       `json:"version"`
    Active      bool      `json:"active"`
    Nodes       []Node    `json:"nodes"`
    Edges       []Edge    `json:"edges"`
    CreatedAt   string    `json:"createdAt,omitempty"`
    UpdatedAt   string    `json:"updatedAt,omitempty"`
}
```

### Node
```go
type Node struct {
    ID       string                 `json:"id"`
    Type     string                 `json:"type"`
    Config   map[string]interface{} `json:"config,omitempty"`
    Position Position               `json:"position,omitempty"`
}
```

### Edge
```go
type Edge struct {
    ID           string `json:"id"`
    Source       string `json:"source"`
    Target       string `json:"target"`
    SourceHandle string `json:"sourceHandle,omitempty"`
    TargetHandle string `json:"targetHandle,omitempty"`
}
```

## 🔄 Fluxo de Execução

1. **Requisição de execução** chega ao servidor
2. **Executor** carrega o workflow do storage
3. **Valida** a estrutura do workflow (DAG válido, nós, arestas)
4. **Encontra nós raiz** (sem dependências)
5. **Executa recursivamente**:
   - Executa nós em paralelo quando possível (via goroutines)
   - Aguarda dependências completarem antes de prosseguir
   - Coleta resultados em `ExecutionState`
6. **Persiste logs** de execução
7. **Retorna resultado** ao cliente

## 🎯 Próximos Passos

- [ ] Criar more specialized components (HTTP, Database, Webhook, etc)
- [ ] Adicionar suporte a variáveis e expressões
- [ ] Implementar error handling e retry logic
- [ ] Adicionar scheduling/triggers
- [ ] Criar UI com React/Templ
- [ ] Adicionar suporte a PostgreSQL
- [ ] Implementar job queue com Redis
- [ ] Adicionar testes unitários

## 📄 Licença

MIT

---

**Desenvolvido por**: peixotoleonardo
