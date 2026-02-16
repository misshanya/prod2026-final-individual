package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	decisions prometheus.Counter
}

func New() *Metrics {
	return &Metrics{
		decisions: promauto.NewCounter(prometheus.CounterOpts{
			Name: "decisions_total",
			Help: "Total number of decisions made by the engine",
		}),
	}
}

func (m *Metrics) DecisionMade() {
	m.decisions.Inc()
}
