// This file was generated from JSON Schema using quicktype, do not modify it directly.
// To parse and unparse this JSON data, add this code to your project and do:
//
//    balancesResponse, err := UnmarshalBalancesResponse(bytes)
//    bytes, err = balancesResponse.Marshal()

package selectel_balance

import "encoding/json"

func UnmarshalBalancesResponse(data []byte) (BalancesResponse, error) {
	var r BalancesResponse
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *BalancesResponse) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

type BalancesResponse struct {
	Data   Data   `json:"data"`
	Status string `json:"status"`
}

type Data struct {
	Billings   []Billing `json:"billings"`
	DebtStatus string    `json:"debt_status"`
	Settings   Settings  `json:"settings"`
}

type Billing struct {
	Balances          []Balance `json:"balances"`
	BalancesValuesSum int64     `json:"balances_values_sum"`
	BillingType       string    `json:"billing_type"`
	Debt              []Debt    `json:"debt"`
	DebtSum           int64     `json:"debt_sum"`
	FinalSum          int64     `json:"final_sum"`
}

type Balance struct {
	BalanceID   int64  `json:"balance_id"`
	BalanceType string `json:"balance_type"`
	Value       int64  `json:"value"`
}

type Debt struct {
	DebtValue   int64  `json:"debt_value"`
	ServiceID   int64  `json:"service_id"`
	ServiceType string `json:"service_type"`
}

type Settings struct {
	AvaliableBalances []string `json:"avaliable_balances"`
	AvaliableBillings []string `json:"avaliable_billings"`
	Currency          string   `json:"currency"`
	FullUser          bool     `json:"full_user"`
	Mode              string   `json:"mode"`
}
