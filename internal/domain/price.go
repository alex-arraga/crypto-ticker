// internal/domain/price.go
package domain

import "time"

type Currency string

const (
	BTCUSDT Currency = "BTC/USDT"
	ETHUSDT Currency = "ETH/USDT"
	SOLUSDT Currency = "SOL/USDT"
)

type Price struct {
	Symbol    Currency
	Value     float64
	UpdatedAt time.Time
}
