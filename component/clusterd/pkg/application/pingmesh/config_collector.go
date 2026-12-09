// Copyright 2025 Huawei Technologies Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package pingmesh a series of function handle ping mesh configmap create/update/delete
package pingmesh

import (
	"ascend-common/common-utils/hwlog"
	"clusterd/pkg/application/fdapi"
	"clusterd/pkg/common/constant"
)

// ConfigCollector the collector of fault network
func ConfigCollector(_, newInfo constant.ConfigPingMesh, operator string) {
	if operator == constant.AddOperator || operator == constant.UpdateOperator {
		updatePingMeshConfigCM(newInfo)
		return
	}
	hwlog.RunLog.Info("deleting pingmesh config will do nothing to controller")
}

func updatePingMeshConfigCM(newConfigInfo constant.ConfigPingMesh) {
	if !isValidConfigPingMesh(newConfigInfo) {
		return
	}
	hwlog.RunLog.Info("ready to update pingmesh config")
	if isNeedToStop(newConfigInfo) {
		ConfigPingMeshInst.UpdateConfigData(newConfigInfo)
		rasNetDetectInst.Update(&constant.NetFaultInfo{NetFault: constant.RasNetDetectOff})
		fdapi.StopController()
		return
	}
	rasNetDetectInst.Update(&constant.NetFaultInfo{NetFault: constant.RasNetDetectOn})
	if err := ConfigPingMeshInst.UpdateConfig(newConfigInfo); err != nil {
		hwlog.RunLog.Errorf("update pingmesh config from cm failed, error :%s", err.Error())
	}
}

func isNeedToStop(newConfigInfo constant.ConfigPingMesh) bool {
	if newConfigInfo == nil || len(newConfigInfo) == 0 {
		return true
	}
	var retFlag = true
	for _, item := range newConfigInfo {
		if item != nil && item.Activate == constant.RasNetDetectOnStr {
			retFlag = false
			break
		}
	}
	if retFlag {
		hwlog.RunLog.Infof("all activate of the super-pod-x is %s, decide to stop", constant.RasNetDetectOffStr)
	}
	return retFlag
}
