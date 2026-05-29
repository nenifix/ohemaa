package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/nenifix/ohemaa/pkg/cli"
	"github.com/nenifix/ohemaa/pkg/commands"
	"github.com/nenifix/ohemaa/pkg/db"
	"github.com/nenifix/ohemaa/pkg/graph"
	"github.com/nenifix/ohemaa/pkg/installer"
	"github.com/nenifix/ohemaa/pkg/mcp"
	"github.com/nenifix/ohemaa/pkg/telegram"
	"github.com/nenifix/ohemaa/pkg/tui"
)

var version = "v1.0.0"

func main() {
	homeDir := getHomeDir()
	dbPath := filepath.Join(homeDir, "ohemaa.db")
	mcpConfig := filepath.Join(homeDir, "config.mcp.json")

	if err := os.MkdirAll(homeDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
		os.Exit(0)
	}()

	database, err := db.Init(ctx, dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: db init failed: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	mcpClient := mcp.NewClient(mcpConfig)
	graphEngine := graph.NewEngine(database, mcpClient)
	cmdRegistry := commands.NewRegistry(graphEngine, database)
	bot := telegram.NewBot(database, graphEngine, cmdRegistry)

	cfg := &tui.Config{
		HomeDir:   homeDir,
		DBPath:    dbPath,
		MCPConfig: mcpConfig,
		Version:   version,
	}

	if len(os.Args) > 1 && os.Args[1] == "daemon" {
		go bot.Start(ctx)
		<-ctx.Done()
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "--install" {
		installer.Install()
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "--uninstall" {
		installer.Uninstall()
		return
	}

	chatCmd := flag.NewFlagSet("chat", flag.ExitOnError)
	chatQuery := chatCmd.String("q", "", "Single query (headless mode)")
	chatModel := chatCmd.String("m", "", "Model override")
	statusCmd := flag.NewFlagSet("status", flag.ExitOnError)
	modelCmd := flag.NewFlagSet("model", flag.ExitOnError)
	profileCmd := flag.NewFlagSet("profile", flag.ExitOnError)
	reloadCmd := flag.NewFlagSet("reload-mcp", flag.ExitOnError)
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		tui.Run(cfg, database, graphEngine, cmdRegistry, bot)
		return
	}

	switch args[0] {
	case "chat":
		chatCmd.Parse(args[1:])
		if *chatQuery != "" {
			cli.RunChat(ctx, database, graphEngine, cmdRegistry, *chatQuery, *chatModel)
		} else {
			tui.Run(cfg, database, graphEngine, cmdRegistry, bot)
		}
	case "status":
		statusCmd.Parse(args[1:])
		cli.RunStatus(database, mcpClient, graphEngine)
	case "model":
		modelCmd.Parse(args[1:])
		cli.RunModel(database, args)
	case "profile":
		profileCmd.Parse(args[1:])
		cli.RunProfile(database, args)
	case "reload-mcp":
		reloadCmd.Parse(args[1:])
		mcpClient.Reload(ctx, mcpConfig)
		fmt.Println("MCP servers reloaded.")
	default:
		fmt.Fprintf(os.Stderr, "Unknown: %s\n", args[0])
		os.Exit(1)
	}
}

func getHomeDir() string {
	if os.Getenv("OHEMAS_HOME") != "" {
		return os.Getenv("OHEMAS_HOME")
	}
	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.Getenv("HOME")
	}
	return filepath.Join(appData, "Ohemaa")
}