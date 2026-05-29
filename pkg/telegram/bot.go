package telegram

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/nenifix/ohemaa/pkg/commands"
	"github.com/nenifix/ohemaa/pkg/db"
	"github.com/nenifix/ohemaa/pkg/graph"
)

type Bot struct {
	db      *db.DB
	engine  *graph.Engine
	registry *commands.Registry
	mu      sync.RWMutex
	token   string
}

func NewBot(database *db.DB, engine *graph.Engine, registry *commands.Registry) *Bot {
	return &Bot{
		db:       database,
		engine:   engine,
		registry: registry,
	}
}

func (b *Bot) SetToken(token string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.token = token
}

func (b *Bot) Start(ctx context.Context) {
	b.mu.RLock()
	token := b.token
	b.mu.RUnlock()

	if token == "" {
		fmt.Println("Telegram bot: no token configured. Set TELEGRAM_BOT_TOKEN env var.")
		return
	}
	fmt.Printf("Telegram bot starting with token: %s...\n", token[:10])
	<-ctx.Done()
	fmt.Println("Telegram bot stopped.")
}

func (b *Bot) HandleMessage(ctx context.Context, userID int64, text string) string {
	isCmd, err := b.registry.Execute(ctx, text)
	if err != nil {
		return fmt.Sprintf("Error: %v", err)
	}
	if isCmd {
		return "Command executed."
	}
	return "Processing: " + text
}

func (b *Bot) HandleSlashCommand(ctx context.Context, cmd string, args []string) string {
	input := "/" + cmd
	if len(args) > 0 {
		input += " " + strings.Join(args, " ")
	}
	isCmd, err := b.registry.Execute(ctx, input)
	if err != nil {
		return fmt.Sprintf("Error: %v", err)
	}
	if isCmd {
		return "Command /" + cmd + " executed."
	}
	return "Unknown command: /" + cmd
}