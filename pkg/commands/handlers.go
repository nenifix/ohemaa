package commands

import (
	"fmt"
	"strings"
)

type HandlerContext struct {
	SessionID int64
	AgentID   int64
	UserID    int64
}

func ParseSlashCommand(input string) (cmd string, args []string, isCmd bool) {
	if !strings.HasPrefix(input, "/") {
		return "", nil, false
	}
	parts := strings.Fields(input[1:])
	if len(parts) == 0 {
		return "", nil, false
	}
	return strings.ToLower(parts[0]), parts[1:], true
}

func FormatHelp() string {
	var sb strings.Builder
	sb.WriteString("Slash Commands:\n")
	sb.WriteString("  /new [name]      - Start new session\n")
	sb.WriteString("  /reset           - Reset conversation\n")
	sb.WriteString("  /compress        - Compress context\n")
	sb.WriteString("  /status          - System diagnostic card\n")
	sb.WriteString("  /stop            - Kill all workers\n")
	sb.WriteString("  /model <name>    - Change model\n")
	sb.WriteString("  /goal <text>     - Spawn autonomous loop\n")
	sb.WriteString("  /queue <text>    - Queue prompt (alias: /q)\n")
	sb.WriteString("  /steer <text>    - Mid-turn redirect\n")
	sb.WriteString("  /yolo            - Toggle safety off\n")
	sb.WriteString("  /approve         - Approve blocked tool\n")
	return sb.String()
}

func ValidateModelSpec(spec string) error {
	if spec == "" {
		return fmt.Errorf("Model spec required")
	}
	return nil
}

func ValidateGoalSpec(spec string) error {
	if len(spec) < 3 {
		return fmt.Errorf("Goal description too short")
	}
	return nil
}