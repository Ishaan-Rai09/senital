package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// SentinelConfig is written to sentinel.config.json.
type SentinelConfig struct {
	Provider   string `json:"provider"`
	Gateway    string `json:"gateway"`
	ConfigFile string `json:"config_file"`
}

var rootCmd = &cobra.Command{
	Use:   "sentinel",
	Short: "Sentinel CLI — manage your API gateway",
	Long:  "Sentinel CLI helps you configure and interact with the Sentinel API Key Security Gateway.",
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a Sentinel config file",
	RunE:  runInit,
}

func main() {
	rootCmd.AddCommand(initCmd)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runInit(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("⚔  Sentinel Configuration")
	fmt.Println("─────────────────────────")

	provider := prompt(reader, "AI provider (openai/anthropic/gemini/generic)", "openai")
	gateway := prompt(reader, "Gateway URL", "http://localhost:8080")
	configFile := prompt(reader, "Config file name", "sentinel.config.json")

	cfg := SentinelConfig{
		Provider:   provider,
		Gateway:    gateway,
		ConfigFile: configFile,
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configFile, data, 0600); err != nil {
		return fmt.Errorf("failed to write %s: %w", configFile, err)
	}

	fmt.Printf("\n✅  Config written to %s\n", configFile)
	fmt.Printf("\nTo proxy a request, point your AI SDK to:\n")
	fmt.Printf("  %s/proxy/%s/<endpoint>\n\n", gateway, provider)
	fmt.Printf("Example (OpenAI):\n  curl %s/proxy/openai/v1/chat/completions -H 'Authorization: Bearer <SENTINEL_TOKEN>' ...\n", gateway)

	return nil
}

func prompt(r *bufio.Reader, label, defaultVal string) string {
	fmt.Printf("  %s [%s]: ", label, defaultVal)
	input, _ := r.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return defaultVal
	}
	return input
}
