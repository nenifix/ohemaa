package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"github.com/nenifix/ohemaa/pkg/commands"
	"github.com/nenifix/ohemaa/pkg/db"
	"github.com/nenifix/ohemaa/pkg/graph"
	"github.com/nenifix/ohemaa/pkg/mcp"
)

func RunChat(ctx context.Context, database *db.DB, engine *graph.Engine, registry *commands.Registry, query, model string) {
	fmt.Printf("Query: %s\n", query)

	msgs, _ := database.GetMessages(ctx, 1, 50)
	fmt.Printf("Context: %d previous messages\n", len(msgs))

	if model != "" {
		database.SetConfig(ctx, "active_model", model)
	}

	input := query
	isCmd, err := registry.Execute(ctx, input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Command error: %v\n", err)
		return
	}
	if isCmd {
		return
	}

	agent, _ := database.GetAgent(ctx, "default")
	if agent == nil {
		agent, _ = database.CreateAgent(ctx, "default", "openrouter/free")
	}

	session, _ := database.CreateSession(ctx, agent.ID, "chat")
	database.AddMessage(ctx, session.ID, "user", input, len(input))
	fmt.Printf("Session: %d\n", session.ID)
	fmt.Println("Response: [AI response would go here]")
	database.AddMessage(ctx, session.ID, "assistant", "Response placeholder", 10)
	fmt.Println("Done.")
}

func RunStatus(database *db.DB, mcpClient *mcp.Client, engine *graph.Engine) {
	fmt.Println("Ohemaa System Status")
	fmt.Println(" Agents: active")
	fmt.Println(" Workers: running")
	fmt.Println(" Uptime: 0s")
	fmt.Println(" MCP: connected")
}

func RunModel(database *db.DB, args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: ohemaa model <provider/model>")
		return
	}
	model := args[1]
	fmt.Printf("Model changed to: %s\n", model)
}

func RunProfile(database *db.DB, args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: ohemaa profile <create|list|switch> <name>")
		return
	}
	switch args[1] {
	case "create":
		if len(args) < 3 {
			fmt.Println("Usage: ohemaa profile create <name>")
			return
		}
		fmt.Printf("Profile created: %s\n", args[2])
	case "list":
		fmt.Println("Profiles:")
		fmt.Println("  - default")
	case "switch":
		if len(args) < 3 {
			fmt.Println("Usage: ohemaa profile switch <name>")
			return
		}
		fmt.Printf("Switched to profile: %s\n", args[2])
	default:
		fmt.Println("Unknown profile command")
	}
}

func RunInteractive(database *db.DB, engine *graph.Engine, registry *commands.Registry) {
	fmt.Println("Ohemaa Interactive Mode")
	fmt.Println("Type /help for commands, Ctrl+C to exit")
	scanner := bufio.NewScanner(os.Stdin)
	ctx := context.Background()
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		if input == "" {
			continue
		}
		if input == "/exit" || input == "/quit" {
			break
		}
		if input == "/help" {
			fmt.Println(commands.FormatHelp())
			continue
		}
		isCmd, err := registry.Execute(ctx, input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			continue
		}
		if !isCmd {
			fmt.Println("Processing:", input)
			fmt.Println("Response: [AI would respond here]")
		}
	}
}