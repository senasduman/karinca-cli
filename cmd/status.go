package cmd

import (
	"fmt"

	"github.com/karinca-labs/karinca-cli/pkg/config"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Mevcut Karinca Labs API ayarlarını göster",
	Long:  `Global config dosyanızdaki API ayarlarını ve durumunu gösterir.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !config.Exists() {
			fmt.Println("❌ Karinca Labs API ayarları bulunamadı.")
			fmt.Println("\nLütfen önce 'karinca-cli init --api-key YOUR_API_KEY' komutunu çalıştırın.")
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("config yüklenemedi: %w", err)
		}

		configPath, _ := config.GetConfigPath()

		fmt.Println("Karinca Labs API Durumu")
		fmt.Println("=======================")
		fmt.Printf("Config dosyası: %s\n", configPath)
		fmt.Printf("Base URL: %s\n", cfg.BaseURL)
		fmt.Printf("API Key: %s...%s\n", cfg.APIKey[:12], cfg.APIKey[len(cfg.APIKey)-4:])
		fmt.Println("\n✓ API ayarları yapılandırılmış")
		fmt.Println("\nKullanılabilir komutlar:")
		fmt.Println("  karinca-cli test          - API bağlantısını test et")
		fmt.Println("  karinca-cli setup [path]  - Proje için .claude/settings.json oluştur")

		return nil
	},
}
