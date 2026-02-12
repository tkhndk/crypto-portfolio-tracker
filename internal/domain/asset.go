package domain

type Asset struct {
	ID           int     `json:"id"`
	Symbol       string  `json:"symbol"`
	CoinGeckoID  string  `json:"coin_gecko_id"`
	Amount       float64 `json:"amount"`
	BuyPrice     float64 `json:"buy_price"`
	CurrentPrice float64 `json:"current_price"`
}

type Portfolio struct {
	Assets     []Asset `json:"assets"`
	TotalValue float64 `json:"total_value"`
	TotalCost  float64 `json:"total_cost"`
	PnL        float64 `json:"pnl"`
	PnLPercent float64 `json:"pnl_percent"`
}
