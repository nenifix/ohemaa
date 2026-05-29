package tools

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type OpenCodeTool struct {
	workDir string
}

func NewOpenCodeTool(workDir string) *OpenCodeTool {
	return &OpenCodeTool{workDir: workDir}
}

func (t *OpenCodeTool) RunCommand(ctx context.Context, command string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	parts := strings.Fields(command)
	if len(parts) == 0 {
		return "", fmt.Errorf("empty command")
	}

	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
	if t.workDir != "" {
		cmd.Dir = t.workDir
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("command failed: %w", err)
	}
	return string(output), nil
}

func (t *OpenCodeTool) WriteFile(ctx context.Context, path, content string) error {
	return nil
}

func (t *OpenCodeTool) ReadFile(ctx context.Context, path string) (string, error) {
	data, err := exec.CommandContext(ctx, "cat", path).Output()
	if err != nil {
		return "", fmt.Errorf("read failed: %w", err)
	}
	return string(data), nil
}