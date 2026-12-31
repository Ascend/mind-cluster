/* Copyright 2026 Huawei Technologies Co., Ltd.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

// Package common a series of common function
package common

import (
	"ascend-common/common-utils/hwlog"
	"ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"
)

const (
	// ubgInterconType is the interconnect type value of UBG networking
	ubgInterconType = 4
	// uboeInterconType is the interconnect type value of UBOE networking
	uboeInterconType = 2
)

// ubgPortSpec describes the parameter plane UBG ports of one die. UBG ports report the same fault
// code and the same port type as the hyper plane ports, so the port position is the only way to
// tell the two planes apart.
type ubgPortSpec struct {
	dieID int
	ports []int
}

// a960UBGPortSpecs describes the UBG ports of the A960 series, all wired and enabled.
var a960UBGPortSpecs = []ubgPortSpec{
	{dieID: 1, ports: Ascend960UbgPorts},
}

// ubgPortSpecsByCardType maps the card type to its UBG port layout.
var ubgPortSpecsByCardType = map[string][]ubgPortSpec{
	Ascend960: a960UBGPortSpecs,
}

// getUBGPortSpecs returns the UBG port layout of the current card type.
func getUBGPortSpecs() []ubgPortSpec {
	return ubgPortSpecsByCardType[ParamOption.RealCardType]
}

// getTotalUBGPortCount returns the number of UBG ports of the current card type.
func getTotalUBGPortCount() int {
	count := 0
	for _, spec := range getUBGPortSpecs() {
		count += len(spec.ports)
	}
	return count
}

// isUBGScenario reports whether the node is running UBG networking.
func isUBGScenario() bool {
	return ParamOption.SuperPodInterconType == ubgInterconType
}

// IsUBOENetworking reports whether the node is running UBOE networking, where the parameter plane
// status is reported through the UBOE ports.
func IsUBOENetworking() bool {
	return ParamOption.SuperPodInterconType == uboeInterconType
}

// isUBGMemberPort reports whether the port is a parameter plane UBG port of the current card type:
// a UB type port at one of the configured UBG port positions under UBG networking. The port type
// is checked as well, so a port of another type at the same position is never counted as a
// parameter plane port.
func isUBGMemberPort(port common.UBPort) bool {
	if !isUBGScenario() || port.PortType != hccn.UBPortName {
		return false
	}
	for _, spec := range getUBGPortSpecs() {
		if port.UDieId != spec.dieID {
			continue
		}
		for _, portID := range spec.ports {
			if port.PortID == portID {
				return true
			}
		}
	}
	return false
}

// getUBPortDownCounts queries the current down port counts for both planes.
func getUBPortDownCounts(logicID int32) (ubDownCnt, ubgDownCnt int, err error) {
	ports, err := hccn.GetAllUBports(logicID)
	if err != nil {
		hwlog.RunLog.Errorf("logicID(%d) GetAllUBports failed, err: %v", logicID, err)
		return 0, 0, err
	}
	ubDownCnt, ubgDownCnt = countDownUBPorts(logicID, ports)
	return ubDownCnt, ubgDownCnt, nil
}

// countDownUBPorts counts the down ports of the two planes from the given port list. The
// configured UBG ports are all wired and enabled, so only the down UBG ports are counted and their
// total number is getTotalUBGPortCount(). For the hyper plane only a wired non-UBG port that is down
// takes part in the count, its wired state is queried at most once per call.
func countDownUBPorts(logicID int32, ports []common.UBPort) (ubDownCnt, ubgDownCnt int) {
	for _, port := range ports {
		isUBGPort := isUBGMemberPort(port)
		isUBPortDown := port.PortType == hccn.UBPortName && port.LinkStatus == hccn.LinkDown
		if isUBGPort {
			if isUBPortDown {
				ubgDownCnt++
			}
			continue
		}
		// an up port outside the UBG group takes part in no count, its wired state is not queried
		if !isUBPortDown {
			continue
		}
		if !hccn.IsUBPortEnabled(logicID, int32(port.UDieId), int32(port.PortID)) {
			continue
		}
		ubDownCnt++
	}
	return ubDownCnt, ubgDownCnt
}
