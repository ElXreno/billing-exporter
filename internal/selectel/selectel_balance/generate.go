//go:generate quicktype -s schema ../../../schemas/selectel/balance/v3.balances.schema.json -l go --top-level BalancesResponse --package balance -o types.gen.go

package selectel_balance
