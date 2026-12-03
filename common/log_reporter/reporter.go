package log_reporter

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/stackhpc/redfish_exporter/common"
	"github.com/stmcginnis/gofish/schemas"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/log"
)

type LogReporter struct {
	Ctx         *common.CollectionContext
	Log         *slog.Logger
	logServices map[string]*schemas.LogService
	attributes  []attribute.KeyValue
	/// Map of log service ID to timestamp of latest log collected
	latestLogTimestamp map[string]string
	mu                 *common.StringKeyLock
	name               string
	childrenUpdateMu   *sync.Mutex
}

func NewLogReporter(ctx *common.CollectionContext, logger *slog.Logger, parent string, attributes ...attribute.KeyValue) *LogReporter {
	name := fmt.Sprintf("%s.log_service", parent)
	log := logger.With(
		"collector", name,
	)
	return &LogReporter{
		Ctx:                ctx,
		Log:                log,
		logServices:        make(map[string]*schemas.LogService),
		attributes:         attributes,
		latestLogTimestamp: make(map[string]string),
		mu:                 common.NewStringKeyLock(),
		name:               name,
		childrenUpdateMu:   &sync.Mutex{},
	}
}

func mapEventSeverity(severity schemas.EventSeverity) log.Severity {
	switch severity {
	case "Critical":
		return log.SeverityError
	case "Warning":
		return log.SeverityWarn
	case "OK":
		return log.SeverityInfo
	default:
		return log.SeverityUndefined
	}
}

func (c *LogReporter) reportLogEntry(name string, entry *schemas.LogEntry, attributes ...attribute.KeyValue) error {
	logger := otel.GetLoggerProvider().Logger(name)

	timestamp, err := time.Parse(time.RFC3339, entry.Created)
	if err != nil {
		timestamp = time.Now()
		c.Log.Error("failed to parse log timestamp as RFC3339", "timestamp", entry.Created)
	}

	var record log.Record
	record.SetTimestamp(timestamp)
	record.SetObservedTimestamp(time.Now())
	record.SetBody(attribute.StringValue(entry.Message))
	record.SetSeverityText(string(entry.Severity))
	record.SetSeverity(mapEventSeverity(entry.Severity))

	combined := append(attributes,
		attribute.String("redfish_exporter.log.entry_type", string(entry.EntryType)),
		attribute.String("redfish_exporter.log.message.id", entry.MessageID),
		attribute.String("redfish_exporter.log.message.vendor_code", entry.VendorCode),
	)
	record.AddAttributes(
		combined...,
	)

	logger.Emit(context.Background(), record)

	return nil
}

func (c *LogReporter) reportService(logService *schemas.LogService) {
	startTime := time.Now()
	logger := c.Log.With("logservice_id", logService.ID)
	logCount, ok := c.Ctx.LogCount[logService.ID]
	if !ok {
		logCount, ok = c.Ctx.LogCount["DEFAULT"]
		if !ok {
			logCount = -1
		}
	}

	var logEntries []*schemas.LogEntry
	var err error
	if logCount == -1 {
		logEntries, err = logService.Entries()
	} else {
		logEntries, err = logService.FilteredEntries(schemas.WithTop(logCount))
	}
	if err != nil {
		logger.Error("error getting log entries", "err", err)
		return
	} else if logEntries == nil {
		logger.Debug("no log entries found")
		return
	}

	sorted := slices.Clone(logEntries)
	slices.SortFunc(sorted, func(a, b *schemas.LogEntry) int {
		return cmp.Compare(a.Created, b.Created)
	})

	c.mu.Lock(logService.ID)
	// Ensures no races on event timestamp from parallel scrapes
	for _, entry := range sorted {
		latestLogTimestamp, exists := c.latestLogTimestamp[logService.ID]
		if !exists {
			latestLogTimestamp = "0"
		}
		if entry.Created <= latestLogTimestamp {
			break
		}

		attributes := slices.Clone(c.attributes)
		attributes = append(attributes,
			attribute.String("redfish_exporter.log_service.id", logService.ID),
			attribute.String("redfish_exporter.log_service.name", logService.Name),
		)

		if err := c.reportLogEntry(c.name, entry,
			attributes...,
		); err != nil {
			logger.Error("failed to report log entry", "err", err)
			continue
		}

		c.latestLogTimestamp[logService.ID] = entry.Created
	}
	c.mu.Unlock(logService.ID)

	logger.Debug("log service reporting complete", "duration", time.Now().Sub(startTime))
}

// /Update the list of child log services, reporting logs for any new ones
func (c *LogReporter) UpdateChildren(children []*schemas.LogService) {
	updated_children := make([]string, 0, len(children))
	wg := &sync.WaitGroup{}
	c.childrenUpdateMu.Lock()
	for _, logService := range children {
		updated_children = append(updated_children, logService.ID)
		_, exists := c.logServices[logService.ID]
		if !exists {
			c.Log.Debug("found new log service", "logservice_id", logService.ID)
			c.logServices[logService.ID] = logService
			wg.Go(func() { c.reportService(logService) })
		}
	}

	// Clear children for LogServices that no longer exist
	for ID, _ := range c.logServices {
		if !slices.Contains(updated_children, ID) {
			c.Log.Debug("deleted stale log service", "logservice_id", ID)
			delete(c.logServices, ID)
		}
	}
	c.childrenUpdateMu.Unlock()
	wg.Wait()
}

func (c *LogReporter) Report() {
	startTime := time.Now()
	wg := &sync.WaitGroup{}

	// We need to make sure we aren't iterating over logServices when updateChildren
	// is running - but it's ok if the reporting is running during updateChildren.
	c.childrenUpdateMu.Lock()
	for _, logService := range c.logServices {
		wg.Go(func() { c.reportService(logService) })
	}
	c.childrenUpdateMu.Unlock()

	wg.Wait()
	c.Log.Debug("log reporting complete for all services", "duration", time.Now().Sub(startTime))
}
