# Karinca CLI

Karinca Labs API'nizi tüm projelerinizde kolayca kullanmanızı sağlayan CLI aracı.

## Özellikler

- ✅ Global API key yönetimi
- ✅ Otomatik proje kurulumu
- ✅ API bağlantı testi
- ✅ Karinca Labs token kullanımını doğrulama
- ✅ Tüm projelerinizde tek komutla kurulum

## Kurulum

```bash
cd karinca-cli
go mod tidy
go build -o karinca-cli
```

Windows için:
```bash
go build -o karinca-cli.exe
```

## Kullanım

### 1. İlk Kurulum (Tek Sefer)

API key'inizi global olarak kaydedin:

```bash
./karinca-cli init --api-key sk-karinca_9tuNKe1Y_Pc_gNH5MQ57Jp7Vw2BZB99O
```

Bu komut API ayarlarınızı `~/.karinca/config.json` dosyasına kaydeder.

### 2. API Bağlantısını Test Edin

```bash
./karinca-cli test
```

Bu komut Karinca Labs API'ye test çağrısı yapar ve bağlantıyı doğrular.

### 3. Yeni Projelerde Kullanım

Herhangi bir projede `.claude/settings.json` dosyası oluşturmak için:

```bash
cd /path/to/your/project
karinca-cli setup
```

Veya başka bir proje için:

```bash
karinca-cli setup /path/to/another/project
```

### 4. Durum Kontrolü

Mevcut ayarlarınızı görmek için:

```bash
./karinca-cli status
```

## Komutlar

| Komut | Açıklama |
|-------|----------|
| `init --api-key KEY` | API key'inizi global olarak kaydet |
| `test` | API bağlantısını test et |
| `setup [path]` | Proje için .claude/settings.json oluştur |
| `status` | Mevcut API ayarlarını göster |

## Örnek Kullanım Senaryosu

```bash
# 1. İlk kurulum (bir kere)
karinca-cli init --api-key sk-karinca_YOUR_API_KEY

# 2. Test et
karinca-cli test

# 3. Proje 1'de kullan
cd ~/projects/web-app
karinca-cli setup

# 4. Proje 2'de kullan
cd ~/projects/mobile-app
karinca-cli setup

# 5. Proje 3'te kullan
cd ~/projects/data-pipeline
karinca-cli setup
```

## Dosya Yapısı

```
~/.karinca/
  └── config.json          # Global API ayarları

your-project/
  └── .claude/
      └── settings.json    # Proje-spesifik ayarlar
```

## Güvenlik

- API key'iniz `~/.karinca/config.json` dosyasında güvenli şekilde saklanır (0600 izinleri)
- Proje ayarları `.claude/settings.json` dosyasında saklanır
- `.claude/` klasörünü `.gitignore`'a eklemeyi unutmayın

## Lisans

MIT
