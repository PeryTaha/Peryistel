# 🔐 Peryistel — Dinamik Feistel Şifreleme Sistemi

Peryistel, SHA-256 tabanlı dinamik key schedule ve 4 farklı round function kullanan bir Feistel şifreleme uygulamasıdır. Go ile yazılmış backend ve modern bir web arayüzünden oluşur.

## ✨ Özellikler

- **Dinamik tur sayısı** — anahtardan SHA-256 ile türetilir (8–24 arası)
- **4 farklı F fonksiyonu** — her turda mod döngüsüyle değişir
- **SHA-256 key schedule** — her tur için bağımsız anahtar üretilir
- **64-bit blok boyutu** — PKCS7 padding ile
- **MSSQL geçmiş kaydı** — tüm şifreleme işlemleri veritabanına kaydedilir
- **İnteraktif animasyon** — algoritmanın adım adım görselleştirmesi
- **Feistel ağ görselleştirici** — her turun L/R bloklarını gösterir

---

## 🚀 Kurulum

### Gereksinimler

- [Docker](https://www.docker.com/get-started) (uygulama için)
- [SQL Server](https://www.microsoft.com/tr-tr/sql-server/sql-server-downloads) (veritabanı için — host makinede)

---

### 1. Veritabanı Kurulumu

SQL Server Management Studio (SSMS) veya sqlcmd ile aşağıdaki adımları uygula:

**a) Veritabanını oluştur:**
```sql
CREATE DATABASE perydcode;
```

**b) SQL login oluştur:**
```sql
USE master;
GO
-- Mixed Mode Authentication'ı etkinleştir (registry)
EXEC xp_instance_regwrite 
    N'HKEY_LOCAL_MACHINE', 
    N'Software\Microsoft\MSSQLServer\MSSQLServer',
    N'LoginMode', REG_DWORD, 2;
GO
-- Login oluştur
CREATE LOGIN feisteluser WITH PASSWORD = 'Feistel123!', 
    CHECK_POLICY = OFF, CHECK_EXPIRATION = OFF;
GO
```

**c) Kullanıcıya yetki ver:**
```sql
USE perydcode;
GO
CREATE USER feisteluser FOR LOGIN feisteluser;
GO
ALTER ROLE db_owner ADD MEMBER feisteluser;
GO
```

**d) TCP/IP'yi etkinleştir:**
- SQL Server Configuration Manager'ı aç
- SQL Server Network Configuration → Protocols for MSSQLSERVER
- TCP/IP → Enable
- SQL Server servisini yeniden başlat

**e) Tabloyu oluştur:**
```sql
USE perydcode;
GO
CREATE TABLE SifrelemeGecmisi (
    ID                  INT IDENTITY(1,1) PRIMARY KEY,
    OlusturmaTarihi     DATETIME2 DEFAULT GETDATE(),
    DuzMetin            NVARCHAR(MAX),
    HexSonuc            NVARCHAR(MAX),
    AnahtarKullanilan   NVARCHAR(500),
    TurSayisi           INT,
    Durum               NVARCHAR(50),
    GecikmeMs           FLOAT
);
```

---

### 2. Docker ile Çalıştırma

**Image'ı oluştur:**
```bash
docker build -t peryistel .
```

**Container'ı başlat:**

Windows/Mac (host.docker.internal ile):
```bash
docker run -d \
  -p 8080:8080 \
  -e DB_CONN_STR="server=host.docker.internal;port=1433;database=perydcode;user id=feisteluser;password=Feistel123!;TrustServerCertificate=true;encrypt=disable;" \
  --name peryistel \
  peryistel
```

Linux (host IP ile — `ip addr` ile öğren):
```bash
docker run -d \
  -p 8080:8080 \
  -e DB_CONN_STR="server=172.17.0.1;port=1433;database=perydcode;user id=feisteluser;password=Feistel123!;TrustServerCertificate=true;encrypt=disable;" \
  --name peryistel \
  peryistel
```

**Tarayıcıda aç:**
```
http://localhost:8080
```

---

### 3. Docker Olmadan (Go ile) Çalıştırma

```bash
# Bağımlılıkları indir
go mod download

# Çalıştır
go run .

# veya derle
go build -o peryistel .
./peryistel
```

---

## 🔧 Ortam Değişkenleri

| Değişken | Açıklama | Varsayılan |
|----------|----------|------------|
| `DB_CONN_STR` | MSSQL bağlantı dizesi | `server=.;port=1433;...` |

---

## 📡 API Endpoint'leri

| Method | Endpoint | Açıklama |
|--------|----------|----------|
| POST | `/api/encrypt` | Metin şifrele |
| POST | `/api/decrypt` | Şifreli metni çöz |
| GET  | `/api/history` | Geçmiş kayıtları getir |

**Şifreleme isteği:**
```json
{
  "text": "Merhaba Dünya",
  "key": "gizli-anahtar",
  "rounds": 8
}
```

**Deşifreleme isteği:**
```json
{
  "hexData": "4a3f2c1d...",
  "key": "gizli-anahtar",
  "rounds": 8
}
```

---

## 🧠 Algoritma

```
Şifreleme (n tur):
  Blok → [L₀ | R₀]
  Her tur i için:
    Rᵢ₊₁ = Lᵢ ⊕ F(Rᵢ, Kᵢ)
    Lᵢ₊₁ = Rᵢ
  Sonuç: [Lₙ | Rₙ]

Deşifreleme:
  Aynı yapı, tur anahtarları ters sırada
```

**F Fonksiyonu (mod döngüsü):**
- `mod 0`: XOR + sol döndürme + altın oran çarpımı
- `mod 1`: Toplama + sağ döndürme + sabit XOR
- `mod 2`: S-box nonlineer dönüşüm + döndürme
- `mod 3`: Karma bit karıştırma (avalanche etkisi)

---

## 📁 Proje Yapısı

```
feistel/
├── main.go (yok — server.go ana giriş noktası)
├── server.go      # HTTP sunucu ve API handler'ları
├── cipher.go      # Feistel şifreleme algoritması
├── db.go          # MSSQL veritabanı katmanı
├── go.mod
├── go.sum
├── Dockerfile
├── .dockerignore
├── README.md
└── static/
    └── index.html # Web arayüzü
```

---

## 📜 Lisans

MIT License — özgürce kullanabilirsin.
