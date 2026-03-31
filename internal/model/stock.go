package model

// Stock 股票基础信息
type Stock struct {
	Code        string  `json:"code"`         // 股票代码
	Name        string  `json:"name"`         // 股票名称
	Industry    string  `json:"industry"`     // 所属行业
	ListDate    string  `json:"list_date"`    // 上市日期 (YYYYMMDD)
	TotalShares float64 `json:"total_shares"` // 总股本
	FloatShares float64 `json:"float_shares"` // 流通股本
	MarketType  string  `json:"market_type"`  // 市场类型（主板/创业板/科创板等）
}
