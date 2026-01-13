package instrument

// 用于策略筛选的轻量索引结构（可选）
type InstrumentIndex struct {
	Symbol     string  `json:"symbol"`
	Underlying string  `json:"underlying"`
	Expiry     string  `json:"expiry"`
	Strike     float64 `json:"strike"`
	Type       string  `json:"type"`
}
