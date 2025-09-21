package selectel_provider

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/elxreno/billing-exporter/internal/selectel/selectel_balance"
	"github.com/rs/zerolog/log"
)

type SelectelProvider struct {
	client              http.Client
	selectel_auth_token string
}

const SELECTEL_AUTH_TOKEN_ENV = "SELECTEL_AUTH_TOKEN"
const SELECTEL_AUTH_TOKEN_HEADER = "X-Token"

func New() (*SelectelProvider, error) {
	selectel_auth_token, exists := os.LookupEnv(SELECTEL_AUTH_TOKEN_ENV)

	if !exists {
		err := errors.New(fmt.Sprintf("%s env variable is not defined", SELECTEL_AUTH_TOKEN_ENV))
		log.Fatal().Err(err)
		return nil, err
	}

	return &SelectelProvider{
		client:              http.Client{},
		selectel_auth_token: selectel_auth_token,
	}, nil
}

func (p *SelectelProvider) GetBalances() (*selectel_balance.BalancesResponse, error) {
	log.Debug().Msg("Fetching balances...")
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/%s", selectel_balance.SELECTEL_API, selectel_balance.SELECTEL_API_BALANCES_ENDPOINT), nil)
	if err != nil {
		log.Error().Err(err).Msg("Got an error with httpreq")
		return nil, err
	}

	req.Header.Add(SELECTEL_AUTH_TOKEN_HEADER, p.selectel_auth_token)

	resp, err := p.client.Do(req)
	if err != nil {
		log.Error().Err(err).Msg("Failed to send balances request")
		return nil, err
	}
	defer resp.Body.Close()

	log.Debug().Msg("Request completed")

	if resp.StatusCode != 200 {
		err := errors.New("Balances request returned non-200 status code")
		log.Error().Str("selectel-request-status-code", resp.Status).Err(err).Msg("")
		return nil, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read response")
		return nil, err
	}

	log.Debug().Msg("Deserializing response...")
	balancesResponse, err := selectel_balance.UnmarshalBalancesResponse(body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to unmarshal balance response")
		return nil, err
	}

	log.Debug().Msg("Done")
	return &balancesResponse, nil
}
