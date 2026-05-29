package graph

import (
	"context"
	"fmt"
	"sync"

	"github.com/nenifix/ohemaa/pkg/db"
	"github.com/nenifix/ohemaa/pkg/mcp"
)

type State int

const (
	StateIdle State = iota
	StateRunning
	StatePaused
	StateCompleted
	StateFailed
)

type Node struct {
	ID       string
	Name     string
	State    State
	Children []*Node
	Result   string
	Error    error
}

type Engine struct {
	db     *db.DB
	mcp    *mcp.Client
	mu     sync.RWMutex
	graphs map[string]*Node
	cancel map[string]context.CancelFunc
}

func NewEngine(database *db.DB, mcpClient *mcp.Client) *Engine {
	return &Engine{
		db:     database,
		mcp:    mcpClient,
		graphs: make(map[string]*Node),
		cancel: make(map[string]context.CancelFunc),
	}
}

func (e *Engine) CreateGraph(sessionID int64, rootName string) *Node {
	e.mu.Lock()
	defer e.mu.Unlock()
	node := &Node{
		ID:    fmt.Sprintf("node-%d-%s", sessionID, rootName),
		Name:  rootName,
		State: StateIdle,
	}
	e.graphs[node.ID] = node
	return node
}

func (e *Engine) Execute(ctx context.Context, node *Node) error {
	e.mu.Lock()
	if cancel, ok := e.cancel[node.ID]; ok {
		cancel()
	}
	ctx, cancel := context.WithCancel(ctx)
	e.cancel[node.ID] = cancel
	node.State = StateRunning
	e.mu.Unlock()

	defer func() {
		e.mu.Lock()
		delete(e.cancel, node.ID)
		e.mu.Unlock()
		cancel()
	}()

	for _, child := range node.Children {
		select {
		case <-ctx.Done():
			node.State = StateFailed
			return ctx.Err()
		default:
		}
		if err := e.Execute(ctx, child); err != nil {
			node.State = StateFailed
			node.Error = err
			return err
		}
	}
	node.State = StateCompleted
	return nil
}

func (e *Engine) Stop(nodeID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if cancel, ok := e.cancel[nodeID]; ok {
		cancel()
	}
	if node, ok := e.graphs[nodeID]; ok {
		node.State = StateFailed
	}
}

func (e *Engine) StopAll() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for id, cancel := range e.cancel {
		cancel()
		delete(e.cancel, id)
	}
	for _, node := range e.graphs {
		if node.State == StateRunning {
			node.State = StateFailed
		}
	}
}

func (e *Engine) GetState(nodeID string) State {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if node, ok := e.graphs[nodeID]; ok {
		return node.State
	}
	return StateIdle
}

func (e *Engine) ActiveCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	n := 0
	for _, node := range e.graphs {
		if node.State == StateRunning {
			n++
		}
	}
	return n
}