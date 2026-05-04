package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/primitivelayers/primitivelayers/pkg/primitives"
	"github.com/spf13/cobra"
)

func deprecationsCmd() *cobra.Command {
	var (
		dir        string
		jsonOutput bool
	)

	cmd := &cobra.Command{
		Use:   "deprecations",
		Short: "List deprecated primitives and their lifecycle state",
		RunE: func(cmd *cobra.Command, args []string) error {
			return listDeprecations(dir, jsonOutput)
		},
	}

	cmd.Flags().StringVar(&dir, "dir", "src/primitives", "Directory containing primitive JSON files")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")

	return cmd
}

func listDeprecations(dir string, jsonOutput bool) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return fmt.Errorf("failed to glob primitives: %w", err)
	}

	if len(files) == 0 {
		files, _ = filepath.Glob("*.json")
	}

	type deprecationInfo struct {
		ID            string `json:"id"`
		Version       string `json:"version"`
		State         string `json:"state"`
		SunsetDate    string `json:"sunset_date,omitempty"`
		ReplacementID string `json:"replacement_id,omitempty"`
	}

	var deprecated []deprecationInfo
	now := time.Now().UTC()

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var p primitives.Primitive
		if err := json.Unmarshal(data, &p); err != nil || p.ID == "" {
			continue
		}

		state := p.GetDeprecationState(now)
		if state == primitives.DeprecationNone {
			continue
		}

		info := deprecationInfo{
			ID:      p.ID,
			Version: p.Version,
			State:   string(state),
		}
		if p.Metadata != nil {
			info.SunsetDate = p.Metadata.SunsetDate
			info.ReplacementID = p.Metadata.ReplacementID
		}
		deprecated = append(deprecated, info)
	}

	if jsonOutput {
		output, err := json.MarshalIndent(map[string]interface{}{
			"deprecated": deprecated,
			"total":      len(deprecated),
		}, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON: %w", err)
		}
		fmt.Println(string(output))
		return nil
	}

	if len(deprecated) == 0 {
		fmt.Println("No deprecated primitives found.")
		return nil
	}

	fmt.Printf("Found %d deprecated primitive(s):\n\n", len(deprecated))
	for _, d := range deprecated {
		icon := "⚠"
		if d.State == string(primitives.DeprecationSunset) {
			icon = "🚫"
		}
		fmt.Printf("  %s %s (v%s) — %s\n", icon, d.ID, d.Version, d.State)
		if d.SunsetDate != "" {
			fmt.Printf("      Sunset: %s\n", d.SunsetDate)
		}
		if d.ReplacementID != "" {
			fmt.Printf("      Replacement: %s\n", d.ReplacementID)
		}
	}

	return nil
}
