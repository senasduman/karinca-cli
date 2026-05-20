# Karinca CLI - Hızlı Başlangıç

## Kurulum Tamamlandı!

Karinca Labs API'niz başarıyla yapılandırıldı ve test edildi.

## Dosya Konumları

- **Global Config**: `C:\Users\sena_\.karinca\config.json`
- **CLI Binary**: `C:\Users\sena_\OneDrive\Masaüstü\karinca-labs\karinca-cli\karinca-cli.exe`
- **Proje Settings**: `C:\Users\sena_\OneDrive\Masaüstü\karinca-labs\.claude\settings.json`

## Kullanım

### Her Yerden Erişim İçin PATH'e Ekleyin

**PowerShell (Geçici - Sadece bu oturum için):**
```powershell
$env:PATH += ";C:\Users\sena_\OneDrive\Masaüstü\karinca-labs\karinca-cli"
```

**PowerShell (Kalıcı - Tüm oturumlar için):**
```powershell
[Environment]::SetEnvironmentVariable("Path", $env:Path + ";C:\Users\sena_\OneDrive\Masaüstü\karinca-labs\karinca-cli", "User")
```

PATH'e ekledikten sonra herhangi bir dizinden `karinca-cli` komutunu kullanabilirsiniz.

### Komutlar

```bash
# API durumunu kontrol et
karinca-cli status

# API bağlantısını test et
karinca-cli test

# Yeni bir proje için setup yap
karinca-cli setup /path/to/your/project

# Mevcut dizin için setup yap
cd /path/to/your/project
karinca-cli setup
```

## Test Sonuçları

✅ **API Bağlantısı**: Başarılı  
✅ **Model**: claude-opus-4-7  
✅ **Base URL**: https://api.karincalabs.com  
✅ **API Key**: Doğrulandı  

## Yeni Projelerde Kullanım

Artık herhangi bir projede Karinca Labs API'nizi kullanmak için sadece:

```bash
cd /path/to/new/project
karinca-cli setup
```

Bu komut otomatik olarak `.claude/settings.json` dosyasını oluşturacak ve Karinca Labs API'nizi kullanacak şekilde yapılandıracak.

## İpuçları

1. **Global Config**: API key'iniz `~/.karinca/config.json` dosyasında güvenli şekilde saklanır
2. **Proje Settings**: Her proje için `.claude/settings.json` otomatik oluşturulur
3. **Git**: `.claude/` klasörünü `.gitignore`'a eklemeyi unutmayın
4. **Güvenlik**: Config dosyaları 0600 izinleriyle oluşturulur (sadece siz okuyabilirsiniz)

## Örnek Senaryo

```bash
# Proje 1
cd ~/projects/web-app
karinca-cli setup
# ✓ .claude/settings.json oluşturuldu

# Proje 2
cd ~/projects/mobile-app
karinca-cli setup
# ✓ .claude/settings.json oluşturuldu

# Proje 3
cd ~/projects/data-pipeline
karinca-cli setup
# ✓ .claude/settings.json oluşturuldu
```

Tüm projeleriniz artık Karinca Labs API'nizi kullanıyor.

## Notlar

- 100$ kredi limitiniz tüm projelerinizde paylaşılır
- Her API çağrısı token kullanımını gösterir
- `karinca-cli test` komutuyla bağlantıyı doğrulayabilirsiniz
