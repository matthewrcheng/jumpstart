package cmd

import (
	"fmt"
	"os"

	"github.com/matthewrcheng/jumpstart/internal/config"
	"github.com/matthewrcheng/jumpstart/internal/project"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create [language] [project-name (optional)]",
	Short: "Create a new project using the specified template",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// debugging
		fmt.Println("Create command args:", args)
		lang := args[0]
		// The project name is optional; default to "my-project" if not provided
		name := "my-project"
		if len(args) > 1 {
			name = args[1]
		}

		ide, _ := cmd.Flags().GetString("ide")

		// Set IDE from config if not provided
		if ide == "" {
			cfg, err := config.LoadConfig()
			if err == nil && cfg.IDEs[lang] != "" {
				ide = cfg.IDEs[lang]
			}
		}

		if err := project.Create(lang, name, ide); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println("Project created successfully:", name)
	},
}
