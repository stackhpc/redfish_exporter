package system_test

import (
	"testing"

	"github.com/prometheus/common/promslog"
	"github.com/stackhpc/redfish_exporter/collector/system"
	"github.com/stackhpc/redfish_exporter/common"
	redfish_test "github.com/stackhpc/redfish_exporter/common/test"
)

func TestPublicACD_2026_2(t *testing.T) {
	redfishClient := redfish_test.CreateRedfishClient(t, "DSP2043_2026.2/public-acd")

	ctx := common.CollectionContext{
		RedfishClient: redfishClient,
		CollectLogs:   true,
	}

	promslogConfig := promslog.Config{}
	logger := promslog.New(&promslogConfig)

	collector := system.NewCollector(&ctx, logger)
	expected := `
		redfish_system_bios_info{bios_version="P79 v1.45 (12/06/2017)",hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
		redfish_system_health_rollup{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
       	redfish_system_health_state{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
       	redfish_system_power_state{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
       	redfish_system_state{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
        redfish_system_total_memory_health_rollup{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
       	redfish_system_total_memory_health_state{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
       	redfish_system_total_memory_size{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 96
       	redfish_system_total_memory_state{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
       	redfish_system_total_processor_count{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 2
        redfish_system_total_processor_health_rollup{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
       	redfish_system_total_processor_health_state{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
       	redfish_system_total_processor_state{hostname="web483",resource="ComputerSystem",system_id="437XR1138R2"} 1
	`
	redfish_test.CollectAndCompare(t, collector, expected,
		"redfish_system_state",
		"redfish_system_health_state",
		"redfish_system_health_rollup",
		"redfish_system_power_state",
		"redfish_system_bios_info",
		"redfish_system_total_memory_state",
		"redfish_system_total_memory_health_state",
		"redfish_system_total_memory_health_rollup",
		"redfish_system_total_memory_size",
		"redfish_system_total_processor_state",
		"redfish_system_total_processor_health_state",
		"redfish_system_total_processor_health_rollup",
		"redfish_system_total_processor_count",
	)
}
