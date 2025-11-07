package project

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/matthewrcheng/jumpstart/internal/config"
)

func Create(lang, name, ide string) error {
	targetDir := filepath.Join(getProjectRoot(), name)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	if err := copyTemplate(lang, targetDir); err != nil {
		return fmt.Errorf("failed to copy template: %w", err)
	}

	if err := setupEnv(lang, targetDir); err != nil {
		return fmt.Errorf("failed to set up environment: %w", err)
	}

	if ide != "" {
		return openIDE(ide, targetDir)
	}

	fmt.Println(lang, "project created at", targetDir)
	return nil
}

func getProjectRoot() string {
	// Load from config
	cfg, err := config.LoadConfig()
	if err == nil && cfg.DefaultDir != "" {
		// Create directory if it doesn't exist
		return cfg.DefaultDir
	}
	// Fallback to current working directory
	cwd, _ := os.Getwd()
	return cwd
}

func setupEnv(lang, dir string) error {
	switch lang {
	case "python":
		cmd := exec.Command("python", "-m", "venv", "venv")
		cmd.Dir = dir
		return cmd.Run()
	case "react":
		cmd := exec.Command("npm", "init", "-y")
		cmd.Dir = dir
		return cmd.Run()
	}
	return nil
}

func openIDE(ide, dir string) error {
	cmd := exec.Command(ide, dir)
	return cmd.Start()
}
