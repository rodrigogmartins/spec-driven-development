package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"poc-spec-dd/internal/features/cashback"
	creditanalysis "poc-spec-dd/internal/features/credit_analysis"
	fraudscreening "poc-spec-dd/internal/features/fraud_screening"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Wiring do módulo de análise de crédito (vertical slice: handler de negócio + adaptador HTTP).
	handler := creditanalysis.NewHandler()
	httpHandler := creditanalysis.NewHTTPHandler(handler)
	httpHandler.RegisterRoutes(router)

	// Wiring do módulo de cashback (vertical slice: handler de negócio + adaptador HTTP).
	cashbackHandler := cashback.NewHTTPHandler(cashback.NewHandler())
	cashbackHandler.RegisterRoutes(router)

	// Wiring do módulo de triagem antifraude (vertical slice: handler de negócio + adaptador HTTP).
	fraudHandler := fraudscreening.NewHTTPHandler(fraudscreening.NewHandler())
	fraudHandler.RegisterRoutes(router)

	const addr = ":8080"
	log.Printf("credit-analysis API ouvindo em %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("erro ao subir servidor: %v", err)
	}
}
