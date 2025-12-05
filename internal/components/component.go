package components

import (
	"context"
	"sync"
)

// Component é a interface base para todos os componentes de workflow
type Component interface {
	Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error)
	GetType() ComponentType
	GetID() string
}

// ComponentType define o tipo de componente
type ComponentType string

const (
	TypeInput     ComponentType = "input"
	TypeOutput    ComponentType = "output"
	TypeProcessor ComponentType = "processor"
	TypeTrigger   ComponentType = "trigger"
)

// BaseComponent fornece funcionalidade comum a todos os componentes
type BaseComponent struct {
	ID   string
	Type ComponentType
}

func (bc *BaseComponent) GetID() string {
	return bc.ID
}

func (bc *BaseComponent) GetType() ComponentType {
	return bc.Type
}

// InputComponent representa um ponto de entrada de dados
type InputComponent struct {
	BaseComponent
	Data map[string]interface{}
}

func NewInputComponent(id string, data map[string]interface{}) *InputComponent {
	return &InputComponent{
		BaseComponent: BaseComponent{ID: id, Type: TypeInput},
		Data:          data,
	}
}

func (ic *InputComponent) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	return ic.Data, nil
}

// OutputComponent representa um ponto de saída de dados
type OutputComponent struct {
	BaseComponent
}

func NewOutputComponent(id string) *OutputComponent {
	return &OutputComponent{
		BaseComponent: BaseComponent{ID: id, Type: TypeOutput},
	}
}

func (oc *OutputComponent) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	return input, nil
}

// ProcessorComponent representa um componente que processa dados
type ProcessorComponent struct {
	BaseComponent
	Handler func(context.Context, map[string]interface{}) (map[string]interface{}, error)
}

func NewProcessorComponent(id string, handler func(context.Context, map[string]interface{}) (map[string]interface{}, error)) *ProcessorComponent {
	return &ProcessorComponent{
		BaseComponent: BaseComponent{ID: id, Type: TypeProcessor},
		Handler:       handler,
	}
}

func (pc *ProcessorComponent) Execute(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	if pc.Handler == nil {
		return input, nil
	}
	return pc.Handler(ctx, input)
}

// Registry gerencia o registro de componentes disponíveis
type Registry struct {
	components map[string]Component
	mu         sync.RWMutex
}

func NewRegistry() *Registry {
	return &Registry{
		components: make(map[string]Component),
	}
}

func (r *Registry) Register(id string, component Component) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.components[id] = component
}

func (r *Registry) Get(id string) (Component, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	comp, exists := r.components[id]
	return comp, exists
}

func (r *Registry) List() map[string]Component {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make(map[string]Component)
	for k, v := range r.components {
		result[k] = v
	}
	return result
}
