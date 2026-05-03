package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type EncryptRequest struct {
	Text   string `json:"text"`
	Key    string `json:"key"`
	Rounds int    `json:"rounds"`
}

type DecryptRequest struct {
	HexData string `json:"hexData"`
	Key     string `json:"key"`
	Rounds  int    `json:"rounds"`
}

type Response struct {
	Success bool   `json:"success"`
	Result  string `json:"result"`
	Rounds  int    `json:"rounds"`
	Error   string `json:"error,omitempty"`
}

type HistoryResponse struct {
	Success bool            `json:"success"`
	Records []HistoryRecord `json:"records"`
	Total   int             `json:"total"`
	Rate    float64         `json:"rate"`
	AvgLat  float64         `json:"avgLat"`
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
}

func encryptHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}

	var req EncryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(Response{Success: false, Error: "Geçersiz istek"})
		return
	}

	if req.Text == "" || req.Key == "" {
		json.NewEncoder(w).Encode(Response{Success: false, Error: "Metin ve anahtar boş olamaz"})
		return
	}

	t0 := time.Now()
	cipher := NewFeistelCipher([]byte(req.Key), 64, req.Rounds)
	encrypted := cipher.EncryptBytes([]byte(req.Text))
	hexResult := hex.EncodeToString(encrypted)
	latency := float64(time.Since(t0).Microseconds()) / 1000.0

	// Veritabanına kaydet
	if db != nil {
		if err := SaveHistory(req.Text, hexResult, req.Key, cipher.numRounds, "basarili", latency); err != nil {
			log.Printf("[DB] Kayıt hatası: %v", err)
		}
	}

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Result:  hexResult,
		Rounds:  cipher.numRounds,
	})
}

func decryptHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		return
	}

	var req DecryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(Response{Success: false, Error: "Geçersiz istek"})
		return
	}

	if req.HexData == "" || req.Key == "" {
		json.NewEncoder(w).Encode(Response{Success: false, Error: "Şifreli metin ve anahtar boş olamaz"})
		return
	}

	data, err := hex.DecodeString(req.HexData)
	if err != nil {
		json.NewEncoder(w).Encode(Response{Success: false, Error: "Geçersiz hex formatı"})
		return
	}

	cipher := NewFeistelCipher([]byte(req.Key), 64, req.Rounds)
	decrypted, err := cipher.DecryptBytes(data)
	if err != nil || decrypted == nil {
		json.NewEncoder(w).Encode(Response{Success: false, Error: "Deşifreleme başarısız"})
		return
	}

	json.NewEncoder(w).Encode(Response{
		Success: true,
		Result:  string(decrypted),
		Rounds:  cipher.numRounds,
	})
}

func historyHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)

	if db == nil {
		json.NewEncoder(w).Encode(HistoryResponse{Success: false})
		return
	}

	records, err := GetHistory(50)
	if err != nil {
		log.Printf("[API] History hatası: %v", err)
		json.NewEncoder(w).Encode(HistoryResponse{Success: false})
		return
	}

	total, rate, avgLat := GetStats()

	json.NewEncoder(w).Encode(HistoryResponse{
		Success: true,
		Records: records,
		Total:   total,
		Rate:    rate,
		AvgLat:  avgLat,
	})
}

func main() {
	// Veritabanı bağlantısı
	if err := InitDB(); err != nil {
		log.Printf("[UYARI] Veritabanına bağlanılamadı: %v", err)
		log.Println("[UYARI] Uygulama DB olmadan çalışmaya devam ediyor...")
	}

	// Statik dosyalar
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	// API endpoint'leri
	http.HandleFunc("/api/encrypt", encryptHandler)
	http.HandleFunc("/api/decrypt", decryptHandler)
	http.HandleFunc("/api/history", historyHandler)

	port := "8080"
	fmt.Printf("🔐 Feistel Şifreleme Sunucusu başlatıldı\n")
	fmt.Printf("👉 Tarayıcıda aç: http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
