# Próximos Passos - Roadmap do Projeto

## ✅ Implementado (Sprint 1)

### Core Architecture
- [x] Sistema de componentes com interface base (`Component`)
- [x] Tipos de componentes: Input, Output, Processor, Trigger
- [x] Registry de componentes com thread-safety
- [x] Estrutura de DAG (Nodes, Edges)
- [x] Validação de workflows

### Executor
- [x] Resolução de dependências entre nós
- [x] Execução paralela de nós independentes
- [x] Rastreamento de estado de execução
- [x] Tratamento de erros

### Storage
- [x] Persistência de workflows em JSON
- [x] Logs de execução
- [x] Operações CRUD básicas

### HTTP API
- [x] Health check endpoint
- [x] CRUD de workflows
- [x] Executor de workflows
- [x] Endpoint para listar componentes
- [x] Recuperação de histórico de execuções

---

## 📋 A Fazer - Sprint 2

### 1. **Componentes Especializados**
- [ ] **HTTP Component** - Fazer requisições HTTP
  ```go
  type HTTPComponent struct {
      Method string
      URL    string
      Headers map[string]string
  }
  ```

- [ ] **Database Component** - Consultar/escrever em banco de dados
- [ ] **Transform Component** - Transformar dados (JSON, XML, etc)
- [ ] **Filter Component** - Filtrar dados com condições
- [ ] **Loop Component** - Iterar sobre arrays

### 2. **Variáveis e Expressões**
- [ ] Sistema de variáveis globais
- [ ] Interpolação de strings: `${variable}`
- [ ] Expressões simples: `${input.user.age > 18}`
- [ ] Funções built-in: `${toUpperCase(name)}`

**Exemplo de uso:**
```json
{
  "id": "transform-node",
  "type": "transform",
  "config": {
    "mapping": {
      "full_name": "${input.firstName} ${input.lastName}",
      "email_upper": "${toUpperCase(input.email)}"
    }
  }
}
```

### 3. **Error Handling & Retry**
- [ ] Retry policy configurável
- [ ] Exponential backoff
- [ ] Error handlers (catch & continue)
- [ ] Circuit breaker pattern

**Exemplo:**
```json
{
  "id": "http-call",
  "type": "http",
  "retry": {
    "enabled": true,
    "maxAttempts": 3,
    "delay": "1s"
  },
  "errorHandler": {
    "action": "continue",
    "defaultValue": null
  }
}
```

### 4. **Scheduling & Triggers**
- [ ] Cron triggers
- [ ] Webhook triggers
- [ ] Manual execution
- [ ] Event-based triggers

**Exemplo:**
```go
type CronTrigger struct {
    Schedule string // "0 0 * * *" (daily at midnight)
}
```

### 5. **Validação e Type Checking**
- [ ] Validação de tipos de entrada/saída
- [ ] Schema validation (JSON Schema)
- [ ] Runtime type checking

**Exemplo:**
```json
{
  "id": "input-node",
  "type": "input",
  "outputSchema": {
    "type": "object",
    "properties": {
      "name": { "type": "string" },
      "age": { "type": "number" }
    }
  }
}
```

### 6. **Logging Melhorado**
- [ ] Logs estruturados (JSON)
- [ ] Diferentes níveis (DEBUG, INFO, WARN, ERROR)
- [ ] Trace ID para rastreamento
- [ ] Performance metrics

---

## 🎨 Sprint 3 - Frontend & UI

### 1. **Frontend Editor**
- [ ] Criar UI visual com React ou Vue
- [ ] Drag-and-drop de componentes
- [ ] Conexão visual entre nós
- [ ] Preview em tempo real

### 2. **Templ Integration**
- [ ] Server-side rendering de templates
- [ ] Dashboard de workflows
- [ ] Visualização de execuções

### 3. **Real-time Updates**
- [ ] WebSocket para updates de execução
- [ ] Live logs streaming
- [ ] Status em tempo real

---

## 💾 Sprint 4 - Persistência Avançada

### 1. **PostgreSQL Support**
- [ ] Migrations com Prisma (já tem dependência)
- [ ] Schema: Workflows, Executions, Components
- [ ] Índices para performance
- [ ] Soft deletes

### 2. **Execution History**
- [ ] Timeline de execuções
- [ ] Comparação entre versões
- [ ] Rollback de workflows

### 3. **Audit Logging**
- [ ] Rastreamento de mudanças
- [ ] Quem fez o quê e quando
- [ ] Conformidade e compliance

---

## ⚙️ Sprint 5 - Performance & Scalability

### 1. **Job Queue com Redis**
- [ ] Fila de execuções
- [ ] Multiple workers
- [ ] Rate limiting
- [ ] Priority queues

### 2. **Caching**
- [ ] Cache de componentes
- [ ] Cache de resultados (com TTL)
- [ ] Invalidação inteligente

### 3. **Monitoring**
- [ ] Prometheus metrics
- [ ] Health checks avançados
- [ ] Performance profiling

---

## 🧪 Testes

- [ ] Unit tests para cada componente
- [ ] Integration tests para workflows
- [ ] E2E tests da API
- [ ] Benchmarks de performance

---

## 📚 Documentação

- [ ] API documentation (OpenAPI/Swagger)
- [ ] Component development guide
- [ ] Architecture decision records (ADRs)
- [ ] Contribution guidelines

---

## 🚀 Quick Start para Próximas Implementações

### Template para novo componente:

```go
// internal/components/http_component.go
package components

import (
    "context"
    "io"
    "net/http"
)

type HTTPComponent struct {
    BaseComponent
    Config HTTPConfig
}

type HTTPConfig struct {
    Method   string            `json:"method"`
    URL      string            `json:"url"`
    Headers  map[string]string `json:"headers,omitempty"`
    Body     string            `json:"body,omitempty"`
}

func NewHTTPComponent(id string, config HTTPConfig) *HTTPComponent {
    return &HTTPComponent{
        BaseComponent: BaseComponent{ID: id, Type: "http"},
        Config:        config,
    }
}

func (hc *HTTPComponent) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
    // Implementar lógica HTTP
    return map[string]interface{}{"status": 200}, nil
}
```

Depois registrar em `main.go`:
```go
registry.Register("http", NewHTTPComponent("http", HTTPConfig{}))
```

---

## 📞 Contato & Contribuindo

Para sugestões ou contribuições, abra uma issue no GitHub!
