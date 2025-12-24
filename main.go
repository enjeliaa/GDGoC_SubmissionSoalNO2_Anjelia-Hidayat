package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// --- 1. STRUKTUR DATA (DATABASE SEMENTARA) ---

// Event: Menyimpan data acara dan stok tiket
type Event struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	TotalQuota   int    `json:"total_quota"`
	CurrentStock int    `json:"current_stock"`
}

// Transaction: Menyimpan riwayat pembelian berhasil
type Transaction struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	EventID   int       `json:"event_id"`
	Quantity  int       `json:"quantity"`
	Timestamp time.Time `json:"timestamp"`
}

// BookingRequest: Format data yang dikirim user saat mau beli
type BookingRequest struct {
	UserID   int `json:"user_id"`
	EventID  int `json:"event_id"`
	Quantity int `json:"quantity"`
}

// --- 2. VARIABEL GLOBAL ---
var (
	// Kita pura-pura ini database
	events       = []Event{}
	transactions = []Transaction{}

	// INI ADALAH GATEKEEPER NYA (MUTEX)
	// Mutex berfungsi mengunci data agar tidak direbut orang lain saat sedang diproses
	mutex sync.Mutex
)

// --- 3. FUNGSI UTAMA ---

// Seed Data: Mengisi data dummy awal saat aplikasi jalan
func seedData() {
	events = append(events, Event{
		ID:           1,
		Name:         "GDGoC Konser Amal",
		TotalQuota:   50,
		CurrentStock: 50, // Kita mulai dengan 50 tiket
	})
	fmt.Println(">> Database siap. Event: GDGoC Konser Amal (Stok: 50)")
}

// Handler 1: Melihat daftar event (GET)
func getEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

// Handler 2: Membeli Tiket (POST) -> GATEKEEPER LOGIC DISINI
func bookTicket(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Cek apakah method-nya POST? Kalau bukan, tolak.
	if r.Method != http.MethodPost {
		http.Error(w, "Harus pakai method POST", http.StatusMethodNotAllowed)
		return
	}

	// Baca data yang dikirim user
	var req BookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Data tidak valid", http.StatusBadRequest)
		return
	}

	// === GATEKEEPER MULAI BEKERJA ===
	mutex.Lock() // 🔒 KUNCI PINTU! Cuma 1 user boleh masuk baris ini dalam satu waktu

	// Pastikan pintu dibuka lagi setelah selesai (apapun yang terjadi)
	defer mutex.Unlock() // 🔓 BUKA PINTU nanti

	// 1. Cari Event berdasarkan ID
	var targetEvent *Event
	for i := range events {
		if events[i].ID == req.EventID {
			targetEvent = &events[i]
			break
		}
	}

	// Jika event tidak ada
	if targetEvent == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"msg": "Event tidak ditemukan"})
		return
	}

	// 2. Cek Stok (Inti Logika Gatekeeper)
	if targetEvent.CurrentStock < req.Quantity {
		// Stok kurang? Tolak!
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "Gagal",
			"msg":    "Maaf, tiket habis atau stok tidak cukup!",
		})
		return
	}

	// 3. Jika aman, kurangi stok
	targetEvent.CurrentStock = targetEvent.CurrentStock - req.Quantity

	// 4. Catat transaksi
	newTx := Transaction{
		ID:        len(transactions) + 1,
		UserID:    req.UserID,
		EventID:   req.EventID,
		Quantity:  req.Quantity,
		Timestamp: time.Now(),
	}
	transactions = append(transactions, newTx)

	// === GATEKEEPER SELESAI === (Pintu akan terbuka otomatis karena defer Unlock)

	// Kirim respon sukses
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "Berhasil",
		"msg":        "Tiket berhasil dibeli",
		"sisa_tiket": targetEvent.CurrentStock,
		"data_struk": newTx,
	})
}

// --- 4. SERVER UTAMA ---
func main() {
	// Isi data awal
	seedData()

	// Tentukan Rute (Endpoint)
	http.HandleFunc("/events", getEvents) // Untuk lihat stok
	http.HandleFunc("/book", bookTicket)  // Untuk beli tiket

	// Jalankan Server di port 8080
	fmt.Println(">> Server berjalan di http://localhost:8080")
	fmt.Println(">> Tekan CTRL+C untuk berhenti")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
