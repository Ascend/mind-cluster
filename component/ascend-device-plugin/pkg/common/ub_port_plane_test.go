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
	"errors"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/devmanager/common"
	"ascend-common/devmanager/hccn"
)

// buildTestUBPort builds a UB port used by tests
func buildTestUBPort(dieID, portID int, linkStatus string) common.UBPort {
	return common.UBPort{UDieId: dieID, PortID: portID, PortType: hccn.UBPortName, LinkStatus: linkStatus}
}

// buildA960Ports builds the ports used by the A960 judgement: the four UBG ports of die1 plus
// two non-UBG ports of die0.
func buildA960Ports(downPorts ...int) []common.UBPort {
	downSet := make(map[int]struct{}, len(downPorts))
	for _, portID := range downPorts {
		downSet[portID] = struct{}{}
	}
	ports := make([]common.UBPort, 0, getTotalUBGPortCount()+2)
	for _, spec := range a960UBGPortSpecs {
		for _, portID := range spec.ports {
			status := hccn.LinkUp
			if _, exist := downSet[portID]; exist {
				status = hccn.LinkDown
			}
			ports = append(ports, buildTestUBPort(spec.dieID, portID, status))
		}
	}
	for portID := 1; portID <= 2; portID++ {
		status := hccn.LinkUp
		if _, exist := downSet[portID]; exist {
			status = hccn.LinkDown
		}
		ports = append(ports, buildTestUBPort(0, portID, status))
	}
	return ports
}

// TestIsUBGMemberPort tests the UBG port position judgement
func TestIsUBGMemberPort(t *testing.T) {
	convey.Convey("test isUBGMemberPort", t, func() {
		defer func() { ParamOption = Option{} }()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		spec := a960UBGPortSpecs[0]
		convey.Convey("die1 16~19 are UBG ports", func() {
			for _, portID := range spec.ports {
				convey.So(isUBGMemberPort(buildTestUBPort(spec.dieID, portID, hccn.LinkUp)), convey.ShouldBeTrue)
			}
		})
		convey.Convey("ports before 16 and after 19 of die1 are not UBG ports", func() {
			convey.So(isUBGMemberPort(buildTestUBPort(spec.dieID, spec.ports[0]-1, hccn.LinkUp)),
				convey.ShouldBeFalse)
			convey.So(isUBGMemberPort(buildTestUBPort(spec.dieID, spec.ports[len(spec.ports)-1]+1,
				hccn.LinkUp)), convey.ShouldBeFalse)
		})
		convey.Convey("the same port id on another die is not a UBG port", func() {
			convey.So(isUBGMemberPort(buildTestUBPort(0, spec.ports[0], hccn.LinkUp)), convey.ShouldBeFalse)
		})
		convey.Convey("a port of another type at die1 16~19 is not a UBG port", func() {
			port := buildTestUBPort(spec.dieID, spec.ports[0], hccn.LinkUp)
			port.PortType = hccn.BondingPortName
			convey.So(isUBGMemberPort(port), convey.ShouldBeFalse)
		})
		convey.Convey("die1 16~19 are not UBG ports without UBG networking", func() {
			ParamOption.SuperPodInterconType = 0
			for _, portID := range spec.ports {
				convey.So(isUBGMemberPort(buildTestUBPort(spec.dieID, portID, hccn.LinkUp)),
					convey.ShouldBeFalse)
			}
		})
	})
}

// TestCountDownUBPorts tests counting down UB ports by plane
func TestCountDownUBPorts(t *testing.T) {
	convey.Convey("test getUBPortDownCounts", t, func() {
		defer func() { ParamOption = Option{} }()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		// every port is wired by default, the disabled case is covered separately
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()

		convey.Convey("no port down", func() {
			ports := buildA960Ports()
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 0)
			convey.So(ubgDown, convey.ShouldEqual, 0)
		})
		convey.Convey("one non-UBG port down", func() {
			ports := buildA960Ports(1)
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 1)
			convey.So(ubgDown, convey.ShouldEqual, 0)
		})
		convey.Convey("two UBG ports down", func() {
			ports := buildA960Ports(16, 17)
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 0)
			convey.So(ubgDown, convey.ShouldEqual, 2)
		})
		convey.Convey("all four UBG ports down", func() {
			ports := buildA960Ports(16, 17, 18, 19)
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 0)
			convey.So(ubgDown, convey.ShouldEqual, getTotalUBGPortCount())
		})
		convey.Convey("both kinds of ports down", func() {
			ports := buildA960Ports(1, 16)
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 1)
			convey.So(ubgDown, convey.ShouldEqual, 1)
		})

		convey.Convey("a disabled non-UBG port is not counted", func() {
			// port 1 is down but not wired, port 16 is a down UBG port
			ports := buildA960Ports(1, 16)
			patchDisabled := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
				func(logicID, udieID, portID int32) bool {
					return portID != 1
				})
			defer patchDisabled.Reset()
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 0)
			convey.So(ubgDown, convey.ShouldEqual, 1)
		})

		convey.Convey("UBG ports are counted without querying their wired state", func() {
			ports := buildA960Ports(1, 16)
			queriedUBG := false
			spec := a960UBGPortSpecs[0]
			patchDisabled := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
				func(logicID, udieID, portID int32) bool {
					for _, specPort := range spec.ports {
						if udieID == int32(spec.dieID) && portID == int32(specPort) {
							queriedUBG = true
						}
					}
					return false
				})
			defer patchDisabled.Reset()
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 0)
			convey.So(ubgDown, convey.ShouldEqual, 1)
			convey.So(queriedUBG, convey.ShouldBeFalse)
		})

		convey.Convey("a non-UB port at the UBG position is not counted", func() {
			ports := buildA960Ports()
			spec := a960UBGPortSpecs[0]
			for i := range ports {
				if ports[i].UDieId == spec.dieID && ports[i].PortID == spec.ports[0] {
					ports[i].PortType = hccn.BondingPortName
					ports[i].LinkStatus = hccn.LinkDown
				}
			}
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 0)
			convey.So(ubgDown, convey.ShouldEqual, 0)
		})
		convey.Convey("without UBG networking every UB port belongs to the non-UBG group", func() {
			ParamOption.SuperPodInterconType = 0
			ports := buildA960Ports(16)
			nonUBG, ubgDown := countDownUBPorts(0, ports)
			convey.So(nonUBG, convey.ShouldEqual, 1)
			convey.So(ubgDown, convey.ShouldEqual, 0)
		})
	})
}

// TestGetUBPortDownCounts tests querying down port counts for both planes
func TestGetUBPortDownCounts(t *testing.T) {
	convey.Convey("test getUBPortDownCounts", t, func() {
		defer func() {
			ParamOption = Option{}
		}()
		ParamOption.RealCardType = Ascend960
		ParamOption.SuperPodInterconType = ubgInterconType
		patchEnable := gomonkey.ApplyFunc(hccn.IsUBPortEnabled,
			func(logicID, udieID, portID int32) bool { return true })
		defer patchEnable.Reset()

		convey.Convey("returns the down port counts of the two planes", func() {
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return buildA960Ports(1, 16), nil })
			defer patchPorts.Reset()
			nonUBG, ubgDown, err := getUBPortDownCounts(0)
			convey.So(err, convey.ShouldBeNil)
			convey.So(nonUBG, convey.ShouldEqual, 1)
			convey.So(ubgDown, convey.ShouldEqual, 1)
		})

		convey.Convey("returns the port query error", func() {
			patchPorts := gomonkey.ApplyFunc(hccn.GetAllUBports,
				func(logicID int32) ([]common.UBPort, error) { return nil, errors.New("mock error") })
			defer patchPorts.Reset()
			nonUBG, ubgDown, err := getUBPortDownCounts(0)
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(nonUBG, convey.ShouldEqual, 0)
			convey.So(ubgDown, convey.ShouldEqual, 0)
		})
	})
}
