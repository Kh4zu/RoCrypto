package config

import "os"

func BinanceURL() string {
	return os.Getenv("BINANCE_BASE_URL")
}
