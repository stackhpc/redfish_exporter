package storage_controllers

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stackhpc/redfish_exporter/common"
	"github.com/stmcginnis/gofish/schemas"
)

var (
	Subsystem = "system"

	SystemStorageControllerLabelNames = []string{"system", "hostname", "resource", "storage_controller", "storage_controller_id"}

	metricMap = createMetricMap()
)

func createMetricMap() map[string]common.Metric {
	metrics := make(map[string]common.Metric)

	common.AddToMetricMap(metrics, Subsystem, "storage_controller_state", fmt.Sprintf("system storage controller state,%s", common.StateHelp), SystemStorageControllerLabelNames)
	common.AddToMetricMap(metrics, Subsystem, "storage_controller_health_state", fmt.Sprintf("health of storage controller itself: %s", common.HealthHelp), SystemStorageControllerLabelNames)
	common.AddToMetricMap(metrics, Subsystem, "storage_controller_health_rollup", fmt.Sprintf("health of storage controller, considering dependents: %s", common.HealthHelp), SystemStorageControllerLabelNames)

	return metrics
}

// Implements the prometheus.Collector.
type Collector struct {
	Ctx        *common.CollectionContext
	Log        *slog.Logger
	storage    *schemas.Storage
	hostname   *string
	systemName *string
}

// NewCollector returns a collector that collects storage volume data
func NewCollector(ctx *common.CollectionContext, logger *slog.Logger, storage *schemas.Storage, hostname *string, systemName *string) *Collector {
	return &Collector{
		Ctx: ctx,
		Log: logger.With(
			"collector", "system.storage.storage_controllers",
			"storage", storage.ID,
		),
		storage:    storage,
		hostname:   hostname,
		systemName: systemName,
	}
}

// Describe implemented prometheus.Collector
func Describe(ch chan<- *prometheus.Desc) {
	for _, metric := range metricMap {
		ch <- metric.Desc
	}
}

// Describe implemented prometheus.Collector
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	Describe(ch)
}

func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	startTime := time.Now()
	storageControllers, err := c.storage.Controllers()
	if err != nil {
		c.Log.Info("Errors Getting storagecontrollers from system storage", "err", err)
		return
	}

	wg := &sync.WaitGroup{}
	for _, controller := range storageControllers {
		wg.Go(func() { c.parseController(ch, controller, "StorageController") })
	}
	for _, controller := range c.storage.StorageControllers { // Deprecated in Redfish v1.13.0
		wg.Go(func() { c.parseController(ch, &controller, "Storage") })
	}
	wg.Wait()
	c.Log.Debug("collection complete", "duration", time.Since(startTime))
}

func (c *Collector) parseController(ch chan<- prometheus.Metric, controller *schemas.StorageController, resource string) {
	controllerLabelValues := []string{*c.systemName, *c.hostname, resource, controller.Name, controller.ODataID}
	if stateValue, ok := common.ParseCommonStatusState(controller.Status.State); ok {
		ch <- prometheus.MustNewConstMetric(metricMap["system_storage_controller_state"].Desc, prometheus.GaugeValue, stateValue, controllerLabelValues...)
	}
	if healthStatusValue, ok := common.ParseCommonStatusHealth(controller.Status.Health); ok {
		ch <- prometheus.MustNewConstMetric(metricMap["system_storage_controller_health_state"].Desc, prometheus.GaugeValue, healthStatusValue, controllerLabelValues...)
	}
	if healthRollup, ok := common.ParseCommonStatusHealth(controller.Status.HealthRollup); ok {
		ch <- prometheus.MustNewConstMetric(metricMap["system_storage_controller_health_rollup"].Desc, prometheus.GaugeValue, healthRollup, controllerLabelValues...)
	}
}
