package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/karinca-labs/karinca-cli/pkg/config"
	"github.com/spf13/cobra"
)

type ClaudeSettings struct {
	Env map[string]string `json:"env"`
}

var setupCmd = &cobra.Command{
	Use:   "setup [project-path]",
	Short: "Proje için .claude/settings.json dosyası oluştur",
	Long:  `Mevcut veya belirtilen proje dizininde Karinca Labs API ayarlarıyla .claude/settings.json dosyası oluşturur.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("global config yüklenemedi: %w\nLütfen önce 'karinca-cli init' komutunu çalıştırın", err)
		}

		projectPath := "."
		if len(args) > 0 {
			projectPath = args[0]
		}

		absPath, err := filepath.Abs(projectPath)
		if err != nil {
			return fmt.Errorf("proje yolu çözümlenemedi: %w", err)
		}

		claudeDir := filepath.Join(absPath, ".claude")
		if err := os.MkdirAll(claudeDir, 0755); err != nil {
			return fmt.Errorf(".claude dizini oluşturulamadı: %w", err)
		}

		settingsPath := filepath.Join(claudeDir, "settings.json")

		settings := ClaudeSettings{
			Env: map[string]string{
				"ANTHROPIC_BASE_URL": cfg.BaseURL,
				"ANTHROPIC_API_KEY":  cfg.APIKey,
			},
		}

		data, err := json.MarshalIndent(settings, "", "  ")
		if err != nil {
			return fmt.Errorf("settings serialize edilemedi: %w", err)
		}

		if err := os.WriteFile(settingsPath, data, 0600); err != nil {
			return fmt.Errorf("settings dosyası yazılamadı: %w", err)
		}

		fmt.Printf("✓ Proje ayarları oluşturuldu: %s\n", settingsPath)
		fmt.Printf("  Base URL: %s\n", cfg.BaseURL)
		fmt.Printf("  API Key: %s...%s\n", cfg.APIKey[:12], cfg.APIKey[len(cfg.APIKey)-4:])
		fmt.Println("\nBu proje artık Karinca Labs API'nizi kullanacak!")

		return nil
	},
}
