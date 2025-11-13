module gateway

go 1.21

require (
	github.com/go-chi/chi/v5 v5.2.3
	ledger v0.0.0-00010101000000-000000000000
)

replace ledger => ../ledger
