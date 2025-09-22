package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/elxreno/billing-exporter/internal/selectel/selectel_balance"
	"github.com/elxreno/billing-exporter/internal/selectel/selectel_provider"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Info().Msg("Starting HTTP server...")
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
		log.Info().Msg("Stopped serving new connections")
	}()

	go func() {
		selectel_provider, err := selectel_provider.New()

		if err != nil {
			log.Error().Err(err).Msg("")
			return
		}

		balance, err := selectel_provider.GetBalances()
		if err != nil {
			log.Error().Err(err).Msg("")
			return
		}

		for _, billing := range balance.Data.Billings {
			main_balance_idx := slices.IndexFunc(billing.Balances, func(balance selectel_balance.Balance) bool {
				return balance.BalanceType == "main"
			})
			if main_balance_idx == -1 {
				log.Warn().Msgf("There's no main balance for billing type %s", billing.BillingType)
				continue
			}

			log.Info().Msgf("For %s billing type current main balance is %v RUB", billing.BillingType, billing.Balances[main_balance_idx].Value/100)
		}
	}()

	<-ctx.Done()

	log.Info().Msg("Graceful shutdown...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("HTTP shutdown error")
	}
	log.Info().Msg("Graceful shutdown complete")
}
