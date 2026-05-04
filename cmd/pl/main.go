package main

import (
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var (
	version = "dev"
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
	rootCmd.AddCommand(mcpCommand())
	rootCmd.AddCommand(snapshotCmd())
	rootCmd.AddCommand(generateCmd())
	rootCmd.AddCommand(migrateCmd())
	rootCmd.AddCommand(publishCmd())
	rootCmd.AddCommand(installCmd())
	rootCmd.AddCommand(searchCmd())
	rootCmd.AddCommand(testCmd())
	rootCmd.AddCommand(copilotCmd())
	rootCmd.AddCommand(impactCmd())
	rootCmd.AddCommand(registryCmd())
	rootCmd.AddCommand(tokensCmd())
	rootCmd.AddCommand(previewCmd())
	rootCmd.AddCommand(policyCmd())
	rootCmd.AddCommand(lineageCmd())
	rootCmd.AddCommand(pluginCmd())
	rootCmd.AddCommand(lintCmd())
	rootCmd.AddCommand(promoteCmd())
	rootCmd.AddCommand(deprecationsCmd())
	rootCmd.AddCommand(diffCmd())
	rootCmd.AddCommand(scoreCmd())
	rootCmd.AddCommand(inferConstraintsCmd())
	rootCmd.AddCommand(pullCmd())
	rootCmd.AddCommand(pushCmd())
	rootCmd.AddCommand(statusCmd())
	rootCmd.AddCommand(lockCmd())
	rootCmd.AddCommand(shareCmd())
	rootCmd.AddCommand(createCmd())
	rootCmd.AddCommand(templateCmd())
	rootCmd.AddCommand(webhookCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
