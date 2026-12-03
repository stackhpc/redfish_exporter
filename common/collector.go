package common

import (
	"fmt"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stmcginnis/gofish/schemas"
)

const (
	StateHelp           = "1(Enabled),2(Disabled),3(StandbyOffinline),4(StandbySpare),5(InTest),6(Starting),7(Absent),8(UnavailableOffline),9(Deferring),10(Quiesced),11(Updating)"
	HealthHelp          = "1(OK),2(Warning),3(Critical)"
	SeverityHelp        = HealthHelp
	LinkHelp            = "1(LinkUp),2(NoLink),3(LinkDown)"
	PortLinkHelp        = "1(Up),0(Down)"
	IntrusionSensorHelp = "1(Normal),2(TamperingDetected),3(HardwareIntrusion)"
)

type Metric struct {
	Desc *prometheus.Desc
}

func AddToMetricMap(metricMap map[string]Metric, subsystem, name, help string, variableLabels []string) {
	metricKey := fmt.Sprintf("%s_%s", subsystem, name)
	metricMap[metricKey] = Metric{
		Desc: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, subsystem, name),
			help,
			variableLabels,
			nil,
		),
	}
}

func BoolToFloat64(data bool) float64 {

	if data {
		return float64(1)
	}
	return float64(0)
}

// Checks if an error returned by Gofish was caused by a 401
func ErrorIsAccessDenied(error error) bool {
	switch error.(type) {
	case *schemas.CollectionError:
		errors, _ := error.(*schemas.CollectionError)
		for _, e := range errors.Failures {
			if ErrorIsAccessDenied(e) {
				return true
			}
		}
	case *schemas.Error:
		e, _ := error.(*schemas.Error)
		return e.HTTPReturnedStatusCode == 401
	}

	return false
}
