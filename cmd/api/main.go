// cmd/server/main.go
package main

import (
	"crypto-ticker/internal/adapters"
	"crypto-ticker/internal/application"
	"crypto-ticker/internal/domain"
	"log"
	"net/http"
	"time"
)

func main() {
	notifier := adapters.NewWebSocketNotifier()
	provider := &adapters.MockProvider{}

	btcUsdt := application.NewPriceService(provider, notifier, 3*time.Second, domain.BTCUSDT)
	ethUsdt := application.NewPriceService(provider, notifier, 3*time.Second, domain.ETHUSDT)
	solUsdt := application.NewPriceService(provider, notifier, 3*time.Second, domain.SOLUSDT)

	stop := make(chan struct{})

	go btcUsdt.Start(stop)
	go ethUsdt.Start(stop)
	go solUsdt.Start(stop)

	http.HandleFunc("/ws", notifier.HandleConnections)

	log.Println("Server running on 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
