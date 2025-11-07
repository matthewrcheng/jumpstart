package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var ide string

var rootCmd = &cobra.Command{
	Use:   "jumpstart",
	Short: "Jumpstart is a project scaffolding tool",
	Long:  `Jumpstart is a deverloper productivity tool that helps you quickly scaffold new projects with predefined templates.`,
}

func init() {
	createCmd.Flags().StringVar(&ide, "ide", "", "Preferred IDE for the project")
	rootCmd.AddCommand(createCmd)
	rootCmd.AddCommand(configCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
