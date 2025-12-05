package workflow

import (
	"errors"
	"fmt"
)

// Node representa um nó no workflow
type Node struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Config   map[string]interface{} `json:"config,omitempty"`
	Position Position               `json:"position,omitempty"`
}

// Position representa a posição visual de um nó
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Edge representa uma conexão entre nós
type Edge struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"sourceHandle,omitempty"`
	TargetHandle string `json:"targetHandle,omitempty"`
}

// Workflow representa um fluxo de trabalho completo
type Workflow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Version     int    `json:"version"`
	Active      bool   `json:"active"`
	Nodes       []Node `json:"nodes"`
	Edges       []Edge `json:"edges"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

// NewWorkflow cria um novo workflow
func NewWorkflow(id, name string) *Workflow {
	return &Workflow{
		ID:      id,
		Name:    name,
		Version: 1,
		Nodes:   []Node{},
		Edges:   []Edge{},
	}
}

// AddNode adiciona um nó ao workflow
func (w *Workflow) AddNode(node Node) error {
	if node.ID == "" {
		return errors.New("node ID cannot be empty")
	}

	// Verifica se o nó já existe
	for _, n := range w.Nodes {
		if n.ID == node.ID {
			return fmt.Errorf("node with ID %s already exists", node.ID)
		}
	}

	w.Nodes = append(w.Nodes, node)
	return nil
}

// RemoveNode remove um nó do workflow
func (w *Workflow) RemoveNode(nodeID string) error {
	idx := -1
	for i, n := range w.Nodes {
		if n.ID == nodeID {
			idx = i
			break
		}
	}

	if idx == -1 {
		return fmt.Errorf("node with ID %s not found", nodeID)
	}

	// Remove o nó
	w.Nodes = append(w.Nodes[:idx], w.Nodes[idx+1:]...)

	// Remove as arestas conectadas
	var remainingEdges []Edge
	for _, e := range w.Edges {
		if e.Source != nodeID && e.Target != nodeID {
			remainingEdges = append(remainingEdges, e)
		}
	}
	w.Edges = remainingEdges

	return nil
}

// AddEdge adiciona uma conexão entre nós
func (w *Workflow) AddEdge(edge Edge) error {
	if edge.ID == "" {
		return errors.New("edge ID cannot be empty")
	}

	// Verifica se os nós existem
	sourceExists := false
	targetExists := false

	for _, n := range w.Nodes {
		if n.ID == edge.Source {
			sourceExists = true
		}
		if n.ID == edge.Target {
			targetExists = true
		}
	}

	if !sourceExists {
		return fmt.Errorf("source node %s not found", edge.Source)
	}
	if !targetExists {
		return fmt.Errorf("target node %s not found", edge.Target)
	}

	w.Edges = append(w.Edges, edge)
	return nil
}

// RemoveEdge remove uma conexão
func (w *Workflow) RemoveEdge(edgeID string) error {
	idx := -1
	for i, e := range w.Edges {
		if e.ID == edgeID {
			idx = i
			break
		}
	}

	if idx == -1 {
		return fmt.Errorf("edge with ID %s not found", edgeID)
	}

	w.Edges = append(w.Edges[:idx], w.Edges[idx+1:]...)
	return nil
}

// GetNode retorna um nó específico
func (w *Workflow) GetNode(nodeID string) *Node {
	for i, n := range w.Nodes {
		if n.ID == nodeID {
			return &w.Nodes[i]
		}
	}
	return nil
}

// GetDownstreamNodes retorna todos os nós conectados para baixo de um nó
func (w *Workflow) GetDownstreamNodes(nodeID string) []Node {
	var downstream []Node

	for _, edge := range w.Edges {
		if edge.Source == nodeID {
			if targetNode := w.GetNode(edge.Target); targetNode != nil {
				downstream = append(downstream, *targetNode)
			}
		}
	}

	return downstream
}

// GetUpstreamNodes retorna todos os nós conectados para cima de um nó
func (w *Workflow) GetUpstreamNodes(nodeID string) []Node {
	var upstream []Node

	for _, edge := range w.Edges {
		if edge.Target == nodeID {
			if sourceNode := w.GetNode(edge.Source); sourceNode != nil {
				upstream = append(upstream, *sourceNode)
			}
		}
	}

	return upstream
}

// Validate verifica se o workflow é válido
func (w *Workflow) Validate() error {
	if w.ID == "" {
		return errors.New("workflow ID cannot be empty")
	}
	if w.Name == "" {
		return errors.New("workflow name cannot be empty")
	}
	if len(w.Nodes) == 0 {
		return errors.New("workflow must have at least one node")
	}

	// Verifica referências nas arestas
	nodeMap := make(map[string]bool)
	for _, n := range w.Nodes {
		nodeMap[n.ID] = true
	}

	for _, e := range w.Edges {
		if !nodeMap[e.Source] {
			return fmt.Errorf("edge references non-existent source node: %s", e.Source)
		}
		if !nodeMap[e.Target] {
			return fmt.Errorf("edge references non-existent target node: %s", e.Target)
		}
	}

	return nil
}
