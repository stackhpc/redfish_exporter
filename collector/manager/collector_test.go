package manager_test

import (
	"testing"

	"github.com/prometheus/common/promslog"
	"github.com/stackhpc/redfish_exporter/collector/manager"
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

	collector := manager.NewCollector(&ctx, logger)
	expected := `
		redfish_manager_firmware_info{firmware_version="1.45.455b66-rev4",manager_id="BMC",model="Joo Janta 200",name="Manager",type="BMC"} 1
       	redfish_manager_health_state{manager_id="BMC",model="Joo Janta 200",name="Manager",type="BMC"} 1
       	redfish_manager_power_state{manager_id="BMC",model="Joo Janta 200",name="Manager",type="BMC"} 1
       	redfish_manager_state{manager_id="BMC",model="Joo Janta 200",name="Manager",type="BMC"} 1
	`
	redfish_test.CollectAndCompare(t, collector, expected,
		"redfish_manager_state",
		"redfish_manager_health_state",
		"redfish_manager_power_state",
		"redfish_manager_firmware_info",
	)
}
