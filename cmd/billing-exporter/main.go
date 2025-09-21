package main

import (
	"slices"

	"github.com/elxreno/billing-exporter/internal/selectel/selectel_balance"
	"github.com/elxreno/billing-exporter/internal/selectel/selectel_provider"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func init() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
}

func main() {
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
}
