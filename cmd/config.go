package cmd

import (
	"fmt"
	"os"

	"github.com/matthewrcheng/jumpstart/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config [show|set] [key (for set)] [value (for set)]",
	Short: "View or set configuration options",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		action := args[0]
		switch action {
		case "show":
			configs, err := config.LoadConfig()
			if err != nil {
				fmt.Println("Error loading config:", err)
				os.Exit(1)
			}
			fmt.Println("Current Configuration:")
			for k, v := range map[string]interface{}{
				"default_dir": configs.DefaultDir,
				"ides":        configs.IDEs,
			} {
				fmt.Printf("%s: %v\n", k, v)
			}
		case "set":
			if len(args) != 3 {
				fmt.Println("Usage: config set [key] [value]")
				os.Exit(1)
			}
			key := args[1]
			value := args[2]
			configs, err := config.SetConfig(key, value)
			if err != nil {
				fmt.Println("Error setting config:", err)
				os.Exit(1)
			}
			fmt.Println("Configuration updated. New Configuration:")
			for k, v := range map[string]interface{}{
				"default_dir": configs.DefaultDir,
				"ides":        configs.IDEs,
			} {
				fmt.Printf("%s: %v\n", k, v)
			}
		}
	},
}
