package test

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestCollectAndCompare(t *testing.T) {
	parent := prometheus.NewGauge(prometheus.GaugeOpts{Name: "parent_value", Help: "Parent"})
	child := prometheus.NewGauge(prometheus.GaugeOpts{Name: "child_value", Help: "Child"})
	parent.Set(1)
	child.Set(2)
	collector := prometheus.NewRegistry()
	collector.MustRegister(parent, child)

	t.Run("all families by default", func(t *testing.T) {
		CollectAndCompare(t, collector, "parent_value 1\nchild_value 2")
	})
	t.Run("selected families for a parent collector", func(t *testing.T) {
		CollectAndCompare(t, collector, "parent_value 1", "parent_value")
	})
}
