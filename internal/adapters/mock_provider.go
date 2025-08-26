// internal/adapters/mock_provider.go
package adapters

import (
	"crypto-ticker/internal/domain"
	"math/rand"
	"time"
)

type MockProvider struct{}

func (m *MockProvider) GetPrice(symbol domain.Currency) (domain.Price, error) {
	return domain.Price{
		Symbol:    symbol,
		Value:     10000 + rand.Float64()*1000,
		UpdatedAt: time.Now(),
	}, nil
}
