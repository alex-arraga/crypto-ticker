// internal/application/price_service.go
package application

import (
	"crypto-ticker/internal/domain"
	"crypto-ticker/internal/ports"
	"time"
)

type PriceService struct {
	provider ports.PriceProvider
	notifier ports.Notifier
	interval time.Duration
	symbol   domain.Currency
}

func NewPriceService(p ports.PriceProvider, n ports.Notifier, interval time.Duration, symbol domain.Currency) *PriceService {
	return &PriceService{
		provider: p,
		notifier: n,
		interval: interval,
		symbol:   symbol,
	}
}

func (s *PriceService) Start(stop <-chan struct{}) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			price, err := s.provider.GetPrice(s.symbol)
			if err == nil {
				s.notifier.Broadcast(price)
			}
		case <-stop:
			return
		}
	}
}
