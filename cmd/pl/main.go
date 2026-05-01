package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var (
	version = "0.1.0"
	verbose bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "pl",
		Short: "PrimitiveLayers CLI - Framework for composable primitives",
		Long:  "PrimitiveLayers CLI tool for defining, validating, testing, and publishing composable software primitives.",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if verbose {
				log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
				log.SetOutput(os.Stderr)
			} else {
				log.SetOutput(os.Stderr)
				log.SetFlags(0)
			}
		},
	}

	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose/debug output")

	rootCmd.AddCommand(initCmd())
	rootCmd.AddCommand(validateCmd())
	rootCmd.AddCommand(serveCmd())
	rootCmd.AddCommand(versionCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
