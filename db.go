package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/microsoft/go-mssqldb"
)

var db *sql.DB

// HistoryRecord veritabanındaki bir kaydı temsil eder
type HistoryRecord struct {
	ID        int
	CreatedAt string
	PlainText string
	HexResult string
	KeyUsed   string
	Rounds    int
	Status    string
	Latency   float64
}

// InitDB veritabanına bağlanır ve tabloyu oluşturur
func InitDB() error {
	// Önce environment variable'dan oku, yoksa default kullan
	connStr := os.Getenv("DB_CONN_STR")
	if connStr == "" {
		connStr = "server=.;port=1433;database=perydcode;user id=feisteluser;password=Feistel123!;TrustServerCertificate=true;encrypt=disable;"
	}

	var err error
	db, err = sql.Open("mssql", connStr)
	if err != nil {
		return fmt.Errorf("bağlantı açılamadı: %v", err)
	}

	// Bağlantıyı test et
	if err = db.Ping(); err != nil {
		return fmt.Errorf("veritabanına ulaşılamadı: %v", err)
	}

	// Tabloyu oluştur (yoksa)
	if err = createTable(); err != nil {
		return fmt.Errorf("tablo oluşturulamadı: %v", err)
	}

	log.Println("[DB] perydcode veritabanına bağlandı ✓")
	return nil
}

// createTable şifreleme geçmişi tablosunu oluşturur
func createTable() error {
	query := `
	IF NOT EXISTS (
		SELECT * FROM sysobjects WHERE name='SifrelemeGecmisi' AND xtype='U'
	)
	CREATE TABLE SifrelemeGecmisi (
		ID          INT IDENTITY(1,1) PRIMARY KEY,
		OlusturmaTarihi DATETIME2 DEFAULT GETDATE(),
		DuzMetin    NVARCHAR(MAX),
		HexSonuc    NVARCHAR(MAX),
		AnahtarKullanilan NVARCHAR(500),
		TurSayisi   INT,
		Durum       NVARCHAR(50),
		GecikmeMs   FLOAT
	)`
	_, err := db.Exec(query)
	return err
}

// SaveHistory yeni bir şifreleme kaydını veritabanına ekler
func SaveHistory(plainText, hexResult, keyUsed string, rounds int, status string, latencyMs float64) error {
	query := `INSERT INTO SifrelemeGecmisi (DuzMetin, HexSonuc, AnahtarKullanilan, TurSayisi, Durum, GecikmeMs) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := db.Exec(query, plainText, hexResult, keyUsed, rounds, status, latencyMs)
	if err != nil {
		log.Printf("[DB] SaveHistory hatası: %v", err)
	}
	return err
}

// GetHistory son N kaydı getirir
func GetHistory(limit int) ([]HistoryRecord, error) {
	query := fmt.Sprintf(`
	SELECT TOP (%d) ID, OlusturmaTarihi, DuzMetin, HexSonuc, AnahtarKullanilan, TurSayisi, Durum, GecikmeMs
	FROM SifrelemeGecmisi
	ORDER BY OlusturmaTarihi DESC`, limit)

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("[DB] GetHistory hatası: %v", err)
		return nil, err
	}
	defer rows.Close()

	var records []HistoryRecord
	for rows.Next() {
		var r HistoryRecord
		var t time.Time
		err := rows.Scan(&r.ID, &t, &r.PlainText, &r.HexResult, &r.KeyUsed, &r.Rounds, &r.Status, &r.Latency)
		if err != nil {
			log.Printf("[DB] Scan hatası: %v", err)
			continue
		}
		r.CreatedAt = t.Format("02.01.2006 15:04:05")
		records = append(records, r)
	}
	if records == nil {
		records = []HistoryRecord{}
	}
	return records, nil
}

// GetStats toplam kayıt sayısı ve başarı oranını döner
func GetStats() (total int, successRate float64, avgLatency float64) {
	row := db.QueryRow(`SELECT COUNT(*) FROM SifrelemeGecmisi`)
	row.Scan(&total)

	if total == 0 {
		return 0, 0, 0
	}

	var successCount int
	db.QueryRow(`SELECT COUNT(*) FROM SifrelemeGecmisi WHERE Durum = 'basarili'`).Scan(&successCount)
	successRate = float64(successCount) / float64(total) * 100

	db.QueryRow(`SELECT AVG(GecikmeMs) FROM SifrelemeGecmisi`).Scan(&avgLatency)
	return
}
