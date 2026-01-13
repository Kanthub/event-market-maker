package instrument

// OptionType 期权类型
type OptionType string

const (
	Call OptionType = "C"
	Put  OptionType = "P"
)

// Status 合约状态
type Status string

const (
	Active   Status = "active"
	Inactive Status = "inactive"
	Expired  Status = "expired"
)

// Instrument = 一张期权合约的元数据
type Instrument struct {
	Symbol     string     `json:"symbol"`     // BTC-20260327-100000-C
	Underlying string     `json:"underlying"` // BTC
	Expiry     string     `json:"expiry"`     // 2026-03-27 (ISO)
	Strike     float64    `json:"strike"`     // 100000
	Type       OptionType `json:"type"`       // C / P

	Exchanges []string `json:"exchanges"` // binance / okx / bybit
	Status    Status   `json:"status"`    // active / inactive / expired

	CreatedTsMs int64 `json:"created_ts_ms"`
	UpdatedTsMs int64 `json:"updated_ts_ms"`
}
