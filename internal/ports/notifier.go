// internal/ports/notifier.go
package ports

import "crypto-ticker/internal/domain"

type Notifier interface {
	Broadcast(price domain.Price)
}
