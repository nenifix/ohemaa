package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func Install() {
	if runtime.GOOS != "windows" {
		fmt.Println("Windows install only. For Linux, use 'go build'.")
		return
	}

	execPath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot find binary: %v\n", err)
		os.Exit(1)
	}

	programDir := filepath.Join(os.Getenv("PROGRAMFILES"), "Ohemaa")
	os.MkdirAll(programDir, 0755)

	destPath := filepath.Join(programDir, "ohemaa.exe")
	input, err := os.ReadFile(execPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(destPath, input, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Write error: %v\n", err)
		os.Exit(1)
	}

	appData := filepath.Join(os.Getenv("APPDATA"), "Ohemaa")
	os.MkdirAll(appData, 0755)

	defaultConfig := `{"servers":[{"name":"opencode","command":"opencode","args":["--stdio"]}]}`
	os.WriteFile(filepath.Join(appData, "config.mcp.json"), []byte(defaultConfig), 0644)

	cmd := exec.Command("setx", "PATH", "%PATH%;"+programDir)
	cmd.Run()

	fmt.Printf("Installed to %s\n", destPath)
	fmt.Printf("Config at %s\n", appData)
	fmt.Println("Restart terminal for PATH changes.")
}

func Uninstall() {
	if runtime.GOOS != "windows" {
		fmt.Println("Windows uninstall only.")
		return
	}

	programDir := filepath.Join(os.Getenv("PROGRAMFILES"), "Ohemaa")
	appData := filepath.Join(os.Getenv("APPDATA"), "Ohemaa")

	os.RemoveAll(programDir)
	os.RemoveAll(appData)
	os.Remove(filepath.Join(os.Getenv("LOCALAPPDATA"), "Ohemaa"))

	fmt.Println("Ohemaa uninstalled.")
	fmt.Println("Remove PATH entry manually if needed.")
}