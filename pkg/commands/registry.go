package commands

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/nenifix/ohemaa/pkg/db"
	"github.com/nenifix/ohemaa/pkg/graph"
)

type Registry struct {
	engine  *graph.Engine
	db      *db.DB
	mu      sync.RWMutex
	handlers map[string]Handler
}

type Handler func(ctx context.Context, args []string) error

func NewRegistry(engine *graph.Engine, database *db.DB) *Registry {
	r := &Registry{
		engine:   engine,
		db:       database,
		handlers: make(map[string]Handler),
	}
	r.registerDefaults()
	return r
}

func (r *Registry) registerDefaults() {
	r.handlers["new"] = r.handleNew
	r.handlers["reset"] = r.handleReset
	r.handlers["compress"] = r.handleCompress
	r.handlers["status"] = r.handleStatus
	r.handlers["stop"] = r.handleStop
	r.handlers["model"] = r.handleModel
	r.handlers["goal"] = r.handleGoal
	r.handlers["queue"] = r.handleQueue
	r.handlers["q"] = r.handleQueue
	r.handlers["steer"] = r.handleSteer
	r.handlers["yolo"] = r.handleYolo
	r.handlers["approve"] = r.handleApprove
}

func (r *Registry) Execute(ctx context.Context, input string) (bool, error) {
	if !strings.HasPrefix(input, "/") {
		return false, nil
	}
	parts := strings.Fields(input[1:])
	if len(parts) == 0 {
		return false, nil
	}
	cmd := strings.ToLower(parts[0])
	args := parts[1:]
	r.mu.RLock()
	handler, ok := r.handlers[cmd]
	r.mu.RUnlock()
	if !ok {
		return false, fmt.Errorf("Unknown command: /%s", cmd)
	}
	return true, handler(ctx, args)
}

func (r *Registry) handleNew(ctx context.Context, args []string) error {
	return nil
}

func (r *Registry) handleReset(ctx context.Context, args []string) error {
	r.engine.StopAll()
	return nil
}

func (r *Registry) handleCompress(ctx context.Context, args []string) error {
	return nil
}

func (r *Registry) handleStatus(ctx context.Context, args []string) error {
	fmt.Println("System Status: OK")
	return nil
}

func (r *Registry) handleStop(ctx context.Context, args []string) error {
	r.engine.StopAll()
	return nil
}

func (r *Registry) handleModel(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("Usage: /model <provider>:<name>")
	}
	return r.db.SetConfig(ctx, "active_model", args[0])
}

func (r *Registry) handleGoal(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("Usage: /goal <description>")
	}
	return nil
}

func (r *Registry) handleQueue(ctx context.Context, args []string) error {
	return nil
}

func (r *Registry) handleSteer(ctx context.Context, args []string) error {
	return nil
}

func (r *Registry) handleYolo(ctx context.Context, args []string) error {
	return r.db.SetConfig(ctx, "yolo_mode", "true")
}

func (r *Registry) handleApprove(ctx context.Context, args []string) error {
	return nil
}

func (r *Registry) Register(name string, handler Handler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[strings.ToLower(name)] = handler
}

func (r *Registry) ListCommands() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cmds := make([]string, 0, len(r.handlers))
	for name := range r.handlers {
		cmds = append(cmds, name)
	}
	return cmds
}