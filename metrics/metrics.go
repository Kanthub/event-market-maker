package metrics

import (
	"math/big"

	"github.com/prometheus/client_golang/prometheus"
)

type MarketMakerMetricer interface {
	RecordTotalOrder(num *big.Int)
	RecordEventOrder(num *big.Int)
	RecordOptionOrder(num *big.Int)
}

type MarketMakerMetrics struct {
	totalOrder  *prometheus.GaugeVec
	eventOrder  *prometheus.GaugeVec
	optionOrder *prometheus.GaugeVec
}

func NewMarketMakerMetrics(registry *prometheus.Registry, subsystem string) *MarketMakerMetrics {
	totalOrder := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name:      "total_order",
		Help:      "Total order num",
		Subsystem: subsystem,
	}, []string{"market_maker"})

	eventOrder := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name:      "event_order",
		Help:      "Total event order",
		Subsystem: subsystem,
	}, []string{"market_maker"})

	optionOrder := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name:      "option_order",
		Help:      "Total option order",
		Subsystem: subsystem,
	}, []string{"market_maker"})

	registry.MustRegister(totalOrder)
	registry.MustRegister(eventOrder)
	registry.MustRegister(optionOrder)

	return &MarketMakerMetrics{
		totalOrder:  totalOrder,
		eventOrder:  eventOrder,
		optionOrder: optionOrder,
	}
}

func (rm *MarketMakerMetrics) RecordTotalOrder(describe string, totalOrder *big.Int) {
	rm.totalOrder.WithLabelValues(describe).Set(float64(totalOrder.Uint64()))
}

func (rm *MarketMakerMetrics) RecordEventOrder(describe string, eventOrder *big.Int) {
	rm.eventOrder.WithLabelValues(describe).Set(float64(eventOrder.Uint64()))
}

func (rm *MarketMakerMetrics) RecordOptionOrder(describe string, optionOrder *big.Int) {
	rm.optionOrder.WithLabelValues(describe).Set(float64(optionOrder.Uint64()))
}
