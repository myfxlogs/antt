package regime

// Bar is OHLCV input for regime classification and built-in indicators.
// Aligns with service.KlineResponse fields used by Connect and the experiment worker.
type Bar struct {
	OpenTime   string
	CloseTime  string
	OpenPrice  float64
	HighPrice  float64
	LowPrice   float64
	ClosePrice float64
	Volume     int64
}
