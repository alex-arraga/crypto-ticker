// internal/ports/price_provider.go
package ports

import "crypto-ticker/internal/domain"

type PriceProvider interface {
	GetPrice(symbol domain.Currency) (domain.Price, error)
}
