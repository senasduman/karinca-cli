package cmd

import (
	"fmt"

	"github.com/karinca-labs/karinca-cli/pkg/client"
	"github.com/karinca-labs/karinca-cli/pkg/config"
	"github.com/spf13/cobra"
)

var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Karinca Labs API bağlantısını test et",
	Long:  `Global config'inizdeki API key ile Karinca Labs API'ye test çağrısı yapar.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("config yüklenemedi: %w\nLütfen önce 'karinca-cli init' komutunu çalıştırın", err)
		}

		fmt.Printf("Karinca Labs API'ye bağlanılıyor...\n")
		fmt.Printf("  Base URL: %s\n", cfg.BaseURL)
		fmt.Printf("  API Key: %s...%s\n\n", cfg.APIKey[:12], cfg.APIKey[len(cfg.APIKey)-4:])

		c := client.New(cfg.APIKey, cfg.BaseURL)

		resp, err := c.SendMessage("claude-opus-4-7", "Merhaba! Bu bir test mesajıdır.", 50)
		if err != nil {
			return fmt.Errorf("❌ API testi başarısız: %w", err)
		}

		fmt.Println("✓ API bağlantısı başarılı!")
		fmt.Printf("\nModel: %s\n", resp.Model)
		fmt.Printf("Kullanım:\n")
		fmt.Printf("  Input tokens: %d\n", resp.Usage.InputTokens)
		fmt.Printf("  Output tokens: %d\n", resp.Usage.OutputTokens)

		if len(resp.Content) > 0 {
			fmt.Printf("\nCevap: %s\n", resp.Content[0].Text)
		}

		return nil
	},
}
