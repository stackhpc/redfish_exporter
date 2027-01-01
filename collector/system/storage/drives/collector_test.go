package drives_test

import (
	"testing"

	"github.com/prometheus/common/promslog"
	"github.com/stackhpc/redfish_exporter/collector/system/storage/drives"
	"github.com/stackhpc/redfish_exporter/common"
	redfish_test "github.com/stackhpc/redfish_exporter/common/test"
	"github.com/stretchr/testify/require"
)

func TestPublicApplications_2026_2(t *testing.T) {
	redfishClient := redfish_test.CreateRedfishClient(t, "DSP2043_2026.2/public-applications")

	systems, err := redfishClient.Service.Systems()
	require.NoError(t, err)

	storages, err := systems[0].Storage()
	require.NoError(t, err)

	ctx := common.CollectionContext{
		RedfishClient: redfishClient,
	}

	promslogConfig := promslog.Config{}
	logger := promslog.New(&promslogConfig)

	collector := drives.NewCollector(&ctx, logger, storages[0], &systems[0].HostName, &systems[0].Name)
	expected := `
		redfish_system_storage_drive_capacity{drive="Drive Sample",drive_id="32ADF365C6C1B7BD",hostname="web483",resource="Drive",system="WebFrontEnd483"} 8.99527e+11
       	redfish_system_storage_drive_capacity{drive="Drive Sample",drive_id="35D38F11ACEF7BD3",hostname="web483",resource="Drive",system="WebFrontEnd483"} 8.99527e+11
       	redfish_system_storage_drive_capacity{drive="Drive Sample",drive_id="3D58ECBC375FD9F2",hostname="web483",resource="Drive",system="WebFrontEnd483"} 8.99527e+11
       	redfish_system_storage_drive_capacity{drive="Drive Sample",drive_id="3F5A8C54207B7233",hostname="web483",resource="Drive",system="WebFrontEnd483"} 8.99527e+11
       	redfish_system_storage_drive_health_state{drive="Drive Sample",drive_id="32ADF365C6C1B7BD",hostname="web483",resource="Drive",system="WebFrontEnd483"} 1
       	redfish_system_storage_drive_health_state{drive="Drive Sample",drive_id="35D38F11ACEF7BD3",hostname="web483",resource="Drive",system="WebFrontEnd483"} 1
       	redfish_system_storage_drive_health_state{drive="Drive Sample",drive_id="3D58ECBC375FD9F2",hostname="web483",resource="Drive",system="WebFrontEnd483"} 1
       	redfish_system_storage_drive_health_state{drive="Drive Sample",drive_id="3F5A8C54207B7233",hostname="web483",resource="Drive",system="WebFrontEnd483"} 1
       	redfish_system_storage_drive_state{drive="Drive Sample",drive_id="32ADF365C6C1B7BD",hostname="web483",resource="Drive",system="WebFrontEnd483"} 1
       	redfish_system_storage_drive_state{drive="Drive Sample",drive_id="35D38F11ACEF7BD3",hostname="web483",resource="Drive",system="WebFrontEnd483"} 1
       	redfish_system_storage_drive_state{drive="Drive Sample",drive_id="3D58ECBC375FD9F2",hostname="web483",resource="Drive",system="WebFrontEnd483"} 1
       	redfish_system_storage_drive_state{drive="Drive Sample",drive_id="3F5A8C54207B7233",hostname="web483",resource="Drive",system="WebFrontEnd483"} 1
	`
	redfish_test.CollectAndCompare(t, collector, expected)
}

func TestPublicComposeAction_2026_2(t *testing.T) {
	redfishClient := redfish_test.CreateRedfishClient(t, "DSP2043_2026.2/public-compose-action")

	systems, err := redfishClient.Service.Systems()
	require.NoError(t, err)

	storages, err := systems[0].Storage()
	require.NoError(t, err)

	ctx := common.CollectionContext{
		RedfishClient: redfishClient,
	}

	promslogConfig := promslog.Config{}
	logger := promslog.New(&promslogConfig)

	collector := drives.NewCollector(&ctx, logger, storages[0], &systems[0].HostName, &systems[0].Name)
	expected := `
		redfish_system_storage_drive_capacity{drive="Physical Disk 0:1:0",drive_id="2",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1.000204886016e+12
		redfish_system_storage_drive_capacity{drive="Physical Disk 3:0",drive_id="1",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 2.99999999488e+11
		redfish_system_storage_drive_capacity{drive="Physical Disk 4:0",drive_id="3",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 2.99999999488e+11
		redfish_system_storage_drive_health_rollup{drive="Physical Disk 0:1:0",drive_id="2",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
		redfish_system_storage_drive_health_rollup{drive="Physical Disk 3:0",drive_id="1",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
		redfish_system_storage_drive_health_rollup{drive="Physical Disk 4:0",drive_id="3",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
		redfish_system_storage_drive_health_state{drive="Physical Disk 0:1:0",drive_id="2",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
		redfish_system_storage_drive_health_state{drive="Physical Disk 3:0",drive_id="1",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
		redfish_system_storage_drive_health_state{drive="Physical Disk 4:0",drive_id="3",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
		redfish_system_storage_drive_state{drive="Physical Disk 0:1:0",drive_id="2",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
		redfish_system_storage_drive_state{drive="Physical Disk 3:0",drive_id="1",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
		redfish_system_storage_drive_state{drive="Physical Disk 4:0",drive_id="3",hostname="WIN-02GODDHDJTC",resource="Drive",system="Sled-1"} 1
	`
	redfish_test.CollectAndCompare(t, collector, expected)
}
