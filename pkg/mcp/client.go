package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

type ServerConfig struct {
	Name    string            `json:"name"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

type Config struct {
	Servers []ServerConfig `json:"servers"`
}

type Client struct {
	mu      sync.RWMutex
	config  Config
	servers map[string]*ServerConfig
}

func NewClient(configPath string) *Client {
	c := &Client{
		servers: make(map[string]*ServerConfig),
	}
	c.loadConfig(configPath)
	return c
}

func (c *Client) loadConfig(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(data, &c.config); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}
	for i := range c.config.Servers {
		c.servers[c.config.Servers[i].Name] = &c.config.Servers[i]
	}
	return nil
}

func (c *Client) Reload(ctx context.Context, configPath string) error {
	return c.loadConfig(configPath)
}

func (c *Client) ListServers() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	names := make([]string, 0, len(c.servers))
	for name := range c.servers {
		names = append(names, name)
	}
	return names
}

func (c *Client) ServerCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.servers)
}

func (c *Client) CallTool(ctx context.Context, serverName, toolName string, args map[string]interface{}) (string, error) {
	c.mu.RLock()
	server, ok := c.servers[serverName]
	c.mu.RUnlock()
	if !ok {
		return "", fmt.Errorf("server not found: %s", serverName)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	result := fmt.Sprintf("Tool %s called on server %s", toolName, server.Name)
	_ = ctx
	_ = server
	_ = args
	return result, nil
}

func DefaultConfig() Config {
	return Config{
		Servers: []ServerConfig{
			{
				Name:    "opencode",
				Command: "opencode",
				Args:    []string{"--stdio"},
			},
		},
	}
}