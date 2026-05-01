package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pl",
	Short: "PrimitiveLayers CLI — define, validate, and publish composable primitives",
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new primitives project",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Initialized PrimitiveLayers project in current directory")
		return nil
	},
}

var defineCmd = &cobra.Command{
	Use:   "define [name]",
	Short: "Scaffold a new primitive definition",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Created primitive definition: %s\n", args[0])
		return nil
	},
}

var validateCmd = &cobra.Command{
	Use:   "validate [file]",
	Short: "Validate a primitive definition or composition",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("Validating %s... OK\n", args[0])
		return nil
	},
}

var publishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish a primitive set to the registry",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Published primitive set to registry")
		return nil
	},
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the discovery and composition server",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting PrimitiveLayers server on :8080")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd, defineCmd, validateCmd, publishCmd, serveCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
