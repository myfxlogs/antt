package connect

import (
	"anttrader/internal/regime"
	"anttrader/internal/service"
)

func klinesToRegimeBars(k []*service.KlineResponse) []regime.Bar {
	out := make([]regime.Bar, 0, len(k))
	for _, x := range k {
		if x == nil {
			continue
		}
		out = append(out, regime.Bar{
			OpenTime:   x.OpenTime,
			CloseTime:  x.CloseTime,
			OpenPrice:  x.OpenPrice,
			HighPrice:  x.HighPrice,
			LowPrice:   x.LowPrice,
			ClosePrice: x.ClosePrice,
			Volume:     x.Volume,
		})
	}
	return out
}
