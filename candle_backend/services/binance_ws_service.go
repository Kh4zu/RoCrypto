package services

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// ===== Flexible Float Type =====
// Bisa menerima JSON number atau string
type Float64Flexible float64

func (f *Float64Flexible) UnmarshalJSON(b []byte) error {
	// Jika string: "123.45"
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return err
		}
		*f = Float64Flexible(v)
		return nil
	}

	// Jika number: 123.45
	var v float64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}

	*f = Float64Flexible(v)
	return nil
}

// ===== Binance WS Payload =====
type BinanceWS struct {
	K struct {
		T int64            `json:"t"`
		O Float64Flexible `json:"o"`
		H Float64Flexible `json:"h"`
		L Float64Flexible `json:"l"`
		C Float64Flexible `json:"c"`
		V Float64Flexible `json:"v"`
	} `json:"k"`
}

// ===== Start Binance WS =====
func StartBinanceWS() {
	symbol := strings.ToLower(os.Getenv("SYMBOL"))
	interval := os.Getenv("INTERVAL")

	if symbol == "" {
		symbol = "btcusdt"
	}
	if interval == "" {
		interval = "1m"
	}

	for {
		connectBinance(symbol, interval)
		log.Println("🔁 Reconnecting Binance WS in 3s...")
		time.Sleep(3 * time.Second)
	}
}

// ===== Connect Binance =====
func connectBinance(symbol, interval string) {
	u := url.URL{
		Scheme: "wss",
		Host:   "stream.testnet.binance.vision",
		Path:   fmt.Sprintf("/ws/%s@kline_%s", symbol, interval),
	}

	log.Println("🔗 Connecting Binance WS:", u.String())

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Println("❌ Binance WS dial error:", err)
		return
	}
	defer conn.Close()

	log.Println("📡 Connected Binance WebSocket")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("❌ Binance WS read error:", err)
			return
		}

		var data BinanceWS
		if err := json.Unmarshal(msg, &data); err != nil {
			log.Println("❌ JSON parse error:", err)
			continue
		}

		// kirim ke semua frontend
		Broadcast <- data
	}
}