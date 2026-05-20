package cmd

import (
	"fmt"

	"github.com/karinca-labs/karinca-cli/pkg/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Karinca Labs API ayarlarını global olarak yapılandır",
	Long:  `API key'inizi ve base URL'inizi global config dosyasına kaydeder (~/.karinca/config.json)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey, _ := cmd.Flags().GetString("api-key")
		baseURL, _ := cmd.Flags().GetString("base-url")

		if apiKey == "" {
			return fmt.Errorf("API key gerekli. --api-key flag'ini kullanın")
		}

		if baseURL == "" {
			baseURL = config.DefaultBaseURL
		}

		cfg := &config.Config{
			APIKey:  apiKey,
			BaseURL: baseURL,
		}

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("config kaydedilemedi: %w", err)
		}

		configPath, _ := config.GetConfigPath()
		fmt.Printf("✓ Karinca Labs API ayarları kaydedildi: %s\n", configPath)
		fmt.Printf("  API Key: %s...%s\n", apiKey[:12], apiKey[len(apiKey)-4:])
		fmt.Printf("  Base URL: %s\n", baseURL)
		fmt.Println("\nŞimdi 'karinca-cli test' komutuyla bağlantıyı test edebilirsiniz.")

		return nil
	},
}

func init() {
	initCmd.Flags().StringP("api-key", "k", "", "Karinca Labs API key (zorunlu)")
	initCmd.Flags().StringP("base-url", "u", config.DefaultBaseURL, "API base URL")
	initCmd.MarkFlagRequired("api-key")
}
