/* Copyright 2021-2023 Huawei Technologies Co., Ltd.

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

// Package hccn this for npu hccn info
package hccn

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/limiter"
	"ascend-common/common-utils/utils"
	"ascend-common/devmanager/common"
)

const (
	space   = " "
	newLine = "\n"
	colon   = ":"

	// LinkUp npu interface up
	LinkUp string = "UP"
	// LinkDown npu interface down
	LinkDown string = "DOWN"
	// BondingPortName npu bonding port name
	BondingPortName string = "ETH"
	// UBPortName npu ub port name
	UBPortName      string = "UB"
	opticalPartLen         = 2
	eleventhIndex          = 11
	threePart              = 3
	netSpeedPartLen        = 2
	firstIndex             = 1
	secondIndex            = 2
	secondLast             = 2
	fourthIndex            = 4
	fifthIndex             = 5
	sixthIndex             = 6
	linkStatusPart         = 3
	base64                 = 64
	trafficPartLen         = 4

	cardHealthy = 0

	normalCode   = 1
	abnormalCode = 0

	naValue    = "NA"
	notSupport = "not supported"
	unknownStr = "Unknown!"

	// portEnableKey is the key of port enable status in hccn_tool -port_info output
	portEnableKey = "port_enable"
	// portEnableOn means the port is enabled (wired)
	portEnableOn = "on"

	// Optical module item names, optical type values and table column names.
	// OpticalMediaType is the Media Type value of an optical port in hccn_tool dev_info.
	OpticalMediaType          = "Optical"
	OpticalHostSnrItemPrefix  = "HostSNR Lane"
	OpticalMediaSnrItemPrefix = "MediaSNR Lane"
	OpticalTxVppItemPrefix    = "TxVPP Lane"
	OpticalRxVppItemPrefix    = "RxVPP Lane"
	OpticalTypeKey            = "optical_type"
	OpticalTypeODSP           = "ODSP"
	OpticalTypeLPO            = "LPO"
	tableEmptyValue           = "-"
	snrDecimalBase            = 10

	limitSize = 1024 * 1024
)

type uboeBondBandwidth struct {
	TX *float64
	RX *float64
}

var (
	runHccnCmdMu         sync.Mutex
	ubPortEnabledCache   = make(map[int32]map[string]bool)
	npuDevPortMediaMu    sync.RWMutex
	npuDevPortMediaCache = make(map[int32]map[int]map[int]string)
)

func getInfoFromHccnTool(args ...string) (string, error) {
	const hccnTool = "/usr/local/Ascend/driver/tools/hccn_tool"
	if _, err := utils.CheckPath(hccnTool); err != nil {
		return "", err
	}
	cmd := exec.Command(hccnTool, args...)
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		utils.LdLibPath + "=" + os.Getenv(utils.LdLibPath),
	}
	limitStdout := limiter.NewLimitedWriter(limitSize)
	cmd.Stdout = limitStdout
	cmd.Stderr = limiter.NewLimitedWriter(limitSize)
	err := cmd.Run()
	if err != nil {
		return "", err
	}

	return string(limitStdout.GetBufferBytes()), nil
}

// GetNPULinkStatus exec "hccn_tool -i * -link -g" to get link status
func GetNPULinkStatus(phyID int32) (string, error) {
	args := []string{"-i", strconv.Itoa(int(phyID)), "-link", "-g"}
	// command example: hccn_tool -i 0 -link -g
	// success result example is: link status: DOWN
	hwlog.RunLog.Debugf("hccn_tool command: %v", args)
	outStr, err := getInfoFromHccnTool(args...)
	hwlog.RunLog.Debugf("hccn_tool command exec result: %v", outStr)
	if err != nil {
		return common.Abnormal, buildHccnErr(phyID, "link status", err)
	}
	replacedStr := strings.ReplaceAll(outStr, newLine, "")
	outArr := strings.Split(replacedStr, space)
	if len(outArr) != linkStatusPart {
		return common.Abnormal, buildHccnErr(phyID, "link status",
			fmt.Errorf("length of output %v is not equal to %v", outArr, linkStatusPart))
	}

	status := outArr[secondIndex]
	hwlog.RunLog.Debugf("hccn_tool get npu link status: %s", status)
	return status, nil
}

// GetNPULinkSpeed exec "hccn_tool -i * -speed -g" to get link speed
func GetNPULinkSpeed(phyID int32) (int, error) {
	args := []string{"-i", strconv.Itoa(int(phyID)), "-speed", "-g"}
	// command example: hccn_tool -i 0 -speed -g
	// success result example is: Speed: 100000 Mb/s
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return common.RetError, buildHccnErr(phyID, "link speed", err)
	}
	return getSpeedFromOutStr(outStr, phyID)
}

func getSpeedFromOutStr(outStr string, phyID int32) (int, error) {
	if strings.Contains(outStr, unknownStr) {
		return common.RetError, buildHccnErr(phyID, "link speed", fmt.Errorf("npu link speed is unknown"))
	}
	replacedStr := strings.ReplaceAll(outStr, newLine, "")
	outArr := strings.Split(replacedStr, space)
	if len(outArr) != linkStatusPart {
		return common.RetError, buildHccnErr(phyID, "link speed", fmt.Errorf("length of output %v is not equal to %v",
			outArr, linkStatusPart))
	}
	const midIndex = 1
	speed, err := strconv.Atoi(outArr[midIndex])
	if err != nil {
		return common.RetError, buildHccnErr(phyID, "link speed", fmt.Errorf("covert speed from string failed: %s", err))
	}

	return speed, nil
}

// GetNPULinkUpNum exec "hccn_tool -i * -link_stat -g" to get link up count
func GetNPULinkUpNum(phyID int32) (int, error) {
	args := []string{"-i", strconv.Itoa(int(phyID)), "-link_stat", "-g"}
	// command example: hccn_tool -i 0 -link_stat -g
	// success result include: [device x]link up count : y
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return common.RetError, buildHccnErr(phyID, "link stat", err)
	}

	const (
		linkUpArrLen = 6
		linkUpStr    = "link up count"
	)
	linkUPCount := 0
	lines := strings.Split(outStr, newLine)
	for _, line := range lines {
		if line == "" || !strings.Contains(line, linkUpStr) {
			continue
		}

		linkUpArr := strings.Fields(line)
		if len(linkUpArr) != linkUpArrLen {
			return common.RetError, buildHccnErr(phyID, "link up num", fmt.Errorf("length of output %v is not "+
				"equal to %v", linkUpArr, linkUpArrLen))
		}
		if linkUPCount, err = strconv.Atoi(linkUpArr[linkUpArrLen-1]); err != nil {
			return common.RetError, buildHccnErr(phyID, "link up num",
				fmt.Errorf("covert link up num from string failed: %s", err))
		}
		return linkUPCount, nil
	}

	return common.RetError, buildHccnErr(phyID, "link up num", fmt.Errorf("did not find link up count"))
}

// GetNPUStatInfo exec "hccn_tool -i * -stat -g" to get stat info
func GetNPUStatInfo(phyID int32) (map[string]int, error) {
	args := []string{"-i", strconv.Itoa(int(phyID)), "-stat", "-g"}
	// command example: hccn_tool -i 0 -stat -g
	// success result include: [device x]link up count : y
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return nil, buildHccnErr(phyID, "stat", err)
	}
	lines := strings.Split(outStr, newLine)
	statInfoMap := make(map[string]int)
	const statPartLen = 2
	for _, line := range lines {
		statParts := strings.Split(line, colon)
		if len(statParts) != statPartLen || statParts[1] == "" {
			continue
		}
		statNum, err := strconv.Atoi(statParts[1])
		if err != nil {
			hwlog.RunLog.Errorf("covert stat num of [%s] from string failed: %s", statParts[1], err)
			continue
		}
		statInfoMap[statParts[0]] = statNum
	}

	return statInfoMap, nil
}

// GetNPUOpticalInfo exec "hccn_tool -i * -optical -g" to get optical info
func GetNPUOpticalInfo(phyID int32) (map[string]string, error) {
	args := []string{"-i", strconv.Itoa(int(phyID)), "-optical", "-g"}
	// command example: hccn_tool -i 0 -optical -g
	// success result include: [device x]link up count : y
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return nil, buildHccnErr(phyID, "optical", err)
	}
	lines := strings.Split(outStr, newLine)
	opticalInfoMap := make(map[string]string)
	for _, line := range lines {
		opticalParts := strings.Split(line, colon)
		if len(opticalParts) != opticalPartLen {
			continue
		}
		opticalKey := strings.ReplaceAll(strings.TrimSpace(opticalParts[0]), space, "_")
		opticalValue := strings.TrimSpace(opticalParts[1])
		opticalInfoMap[opticalKey] = opticalValue
	}

	return opticalInfoMap, nil
}

// GetNPUInterfaceTraffic exec "hccn_tool -i * -bandwidth -g" to get bandwidth info
func GetNPUInterfaceTraffic(phyID int32) (float64, float64, error) {
	const (
		noTraffic = common.RetError
		txStr     = "TX:"
		rxStr     = "RX:"
	)

	args := []string{"-i", strconv.Itoa(int(phyID)), "-bandwidth", "-g"}
	// command example: hccn_tool -i 0 -bandwidth -g
	// success result has two lines:
	// Bandwidth TX: 0.00 MB/sec
	// Bandwidth RX: 0.00 MB/sec
	outStr, err := getInfoFromHccnTool(args...)
	hwlog.RunLog.Debugf("hccn_tool command exec result: %v", outStr)
	if err != nil {
		return noTraffic, noTraffic, buildHccnErr(phyID, "interface traffic", err)
	}

	var (
		tx = float64(noTraffic)
		rx = float64(noTraffic)
	)

	lines := strings.Split(outStr, newLine)
	for _, line := range lines {
		if line == "" {
			continue
		}

		trafficArr := strings.Fields(line)
		hwlog.RunLog.Debugf("npu bandwidth split as: %v", trafficArr)
		if len(trafficArr) != trafficPartLen {
			continue
		}
		if strings.Contains(line, txStr) {
			tmpTx, err := strconv.ParseFloat(trafficArr[secondIndex], base64)
			if err != nil {
				hwlog.RunLog.Errorf("get float data from Bandwidth TX err: %s", err)
				continue
			}
			tx = tmpTx
		}
		if strings.Contains(line, rxStr) {
			tmpRx, err := strconv.ParseFloat(trafficArr[secondIndex], base64)
			if err != nil {
				hwlog.RunLog.Errorf("get float data from Bandwidth RX err: %s", err)
				continue
			}
			rx = tmpRx
		}
	}
	return tx, rx, nil
}

// GetFloatDataFromStr get float data from string with space
func GetFloatDataFromStr(str, dataType string) float64 {
	if str == "" || strings.Contains(str, naValue) || strings.Contains(str, notSupport) {
		return common.RetError
	}
	dataParts := strings.Split(str, space)
	if len(dataParts) != opticalPartLen {
		errMsg := fmt.Sprintf("convert %v optical data type failed, "+
			"the length of optical data %v is %v not equal to %d. ", dataType, dataParts, len(dataParts), opticalPartLen)
		hwlog.RunLog.Error(errMsg)
		return common.RetError
	}
	floatData, err := strconv.ParseFloat(dataParts[0], base64)
	if err != nil {
		hwlog.RunLog.Errorf("convert %v optical data type to a floating-point number failed, "+
			"get float data from string %v failed, err: %v", dataType, dataParts[0], err)
		return common.RetError
	}
	return floatData
}

// GetHealthCode return union healthy code
func GetHealthCode(healthCode uint32) int {
	if healthCode == common.UnRetError {
		return common.RetError
	}

	if healthCode == cardHealthy {
		return normalCode
	}
	return abnormalCode
}

// GetLinkStatusCode return union link status code
func GetLinkStatusCode(status string) int {
	if status == common.Abnormal {
		return common.RetError
	}

	if status == LinkUp {
		return normalCode
	}
	return abnormalCode
}

// GetNetworkHealthy return union network healthy code
func GetNetworkHealthy(netCode uint32) int {
	if netCode == common.UnRetError {
		return common.RetError
	}

	if netCode == common.NetworkInit || netCode == common.NetworkSuccess {
		return normalCode
	}
	return abnormalCode
}

func buildHccnErr(phyID int32, msg string, err error) error {
	return fmt.Errorf("phyID(%d),get npu %s info failed,error is :%v", phyID, msg, err)
}

// GetNPULinkStatusNpu exec "hccn_tool -g -link -i device_id -u udie_id -p port_id" to get link status
func GetNPULinkStatusNpu(logicID, udieID, portID int32) (string, error) {
	args := []string{"-g", "-link", "-i", strconv.Itoa(int(logicID)), "-u", strconv.Itoa(int(udieID)), "-p", strconv.Itoa(int(portID))}
	// command example: hccn_tool -g -link -i 58 -u 0 -p 4
	// success result example is: link status: DOWN
	outStr, err := getInfoFromHccnTool(args...)
	hwlog.RunLog.Debugf("hccn_tool command: %v exec result: %v", args, outStr)
	if err != nil {
		return common.Abnormal, buildHccnErrA5("link status", err)
	}
	replacedStr := strings.ReplaceAll(outStr, newLine, "")
	outArr := strings.Split(replacedStr, space)
	if len(outArr) != linkStatusPart {
		return common.Abnormal, buildHccnErrA5("link status",
			fmt.Errorf("length of output %v is not equal to %v", outArr, linkStatusPart))
	}

	status := outArr[secondIndex]
	hwlog.RunLog.Debugf("hccn_tool get npu link status: %s", status)
	return status, nil
}

// GetNPUInterfaceTrafficNpu exec "hccn_tool -g -bandwidth -i device_id -u udie_id -p port_id -time [1-226]" to get bandwidth info
func GetNPUInterfaceTrafficNpu(logicID, udieID int32, port common.NpuDevPortInfo) (float64, float64, error) {
	if port.PortType == BondingPortName {
		return getUboeBandwidth(logicID, int32(port.PortID))
	}
	const (
		noTraffic    = common.RetError
		txStr        = "TX:"
		rxStr        = "RX:"
		durationTime = int32(100)
	)
	args := []string{"-g", "-bandwidth", "-i", strconv.Itoa(int(logicID)), "-u", strconv.Itoa(int(udieID)), "-p",
		strconv.Itoa(port.PortID), "-time", strconv.Itoa(int(durationTime))}
	// success result has two lines:
	// Bandwidth TX: 0.00 MB/sec
	// Bandwidth RX: 0.00 MB/sec
	outStr, err := getInfoFromHccnTool(args...)
	hwlog.RunLog.Debugf("hccn_tool command exec result: %v", outStr)
	if err != nil {
		return noTraffic, noTraffic, buildHccnErrA5("interface traffic", err)
	}
	var (
		tx = float64(noTraffic)
		rx = float64(noTraffic)
	)
	lines := strings.Split(outStr, newLine)
	for _, line := range lines {
		if line == "" {
			continue
		}
		trafficArr := strings.Fields(line)
		hwlog.RunLog.Debugf("npu bandwidth split as: %v", trafficArr)
		if len(trafficArr) != trafficPartLen {
			continue
		}
		if strings.Contains(line, txStr) {
			tmpTx, err := strconv.ParseFloat(trafficArr[secondIndex], base64)
			if err != nil {
				hwlog.RunLog.Errorf("get float data from Bandwidth TX err: %v", err)
				continue
			}
			tx = tmpTx
		}
		if strings.Contains(line, rxStr) {
			tmpRx, err := strconv.ParseFloat(trafficArr[secondIndex], base64)
			if err != nil {
				hwlog.RunLog.Errorf("get float data from Bandwidth RX err: %v", err)
				continue
			}
			rx = tmpRx
		}
	}
	return tx, rx, nil
}

func getUboeBandwidth(logicID, portID int32) (float64, float64, error) {
	const noTraffic = common.RetError
	args := []string{"-g", "-bandwidth", "-i", strconv.Itoa(int(logicID)), "-d", fmt.Sprintf("bond%d", logicID)}
	// success result has two groups:
	// [dev_name: ethcxxx] get bandwidth result
	// Bandwidth TX: 0.00 MB/sec
	// Bandwidth RX: 0.00 MB/sec
	// [dev_name: ethcxxx] get bandwidth result
	// Bandwidth TX: 0.00 MB/sec
	// Bandwidth RX: 0.00 MB/sec
	outStr, err := getInfoFromHccnTool(args...)
	hwlog.RunLog.Debugf("hccn_tool command exec result: %v", outStr)
	if err != nil {
		return noTraffic, noTraffic, buildHccnErrA5("uboe bond interface traffic", err)
	}
	ethInfo0, ethInfo1 := parseUboeBandwidthOutput(outStr)
	var info uboeBondBandwidth
	if portID%2 == 0 {
		info = ethInfo0
	} else {
		info = ethInfo1
	}
	if info.TX == nil || info.RX == nil {
		return noTraffic, noTraffic, nil
	}
	return *info.TX, *info.RX, nil
}

func parseUboeBandwidthOutput(outStr string) (uboeBondBandwidth, uboeBondBandwidth) {
	var group1, group2 uboeBondBandwidth
	currentGroup := &group1
	groupCount := 0
	for _, line := range strings.Split(outStr, newLine) {
		if line == "" {
			continue
		}
		if strings.Contains(line, "[dev_name:") {
			groupCount++
			if groupCount >= 2 {
				currentGroup = &group2
			}
			hwlog.RunLog.Debugf("uboe_bandwidth group count: %v", groupCount)
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != trafficPartLen {
			continue
		}
		hwlog.RunLog.Debugf("npu uboe bandwidth split as: %v", fields)
		if strings.Contains(line, "TX:") {
			if val, err := strconv.ParseFloat(fields[secondIndex], base64); err == nil {
				currentGroup.TX = &val
			}
		}
		if strings.Contains(line, "RX:") {
			if val, err := strconv.ParseFloat(fields[secondIndex], base64); err == nil {
				currentGroup.RX = &val
			}
		}
		hwlog.RunLog.Debugf("uboe bandwidth Tx: %v, Rx:%v", currentGroup.TX, currentGroup.RX)
	}
	return group1, group2
}

// GetNPULinkSpeedNpu exec "hccn_tool -g -speed -i phy_id -u udie_id -p port_id" to get link speed
func GetNPULinkSpeedNpu(logicID, udieID, portID int32) (int, error) {
	args := []string{"-g", "-speed", "-i", strconv.Itoa(int(logicID)), "-u", strconv.Itoa(int(udieID)),
		"-p", strconv.Itoa(int(portID))}
	// command example: hccn_tool -g -speed -i 56 -u 0 -p 4
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return common.RetError, buildHccnErrA5("link speed", err)
	}
	return getSpeedFromStrA5(outStr)
}

func getSpeedFromStrA5(str string) (int, error) {
	if strings.Contains(str, naValue) {
		return common.RetError, buildHccnErrA5("link speed", fmt.Errorf("npu link speed is unknown, port is down"))
	}

	lines := strings.Split(strings.TrimSpace(str), "\n")
	var dataRows []string
	for _, line := range lines {
		if line != "" && !strings.Contains(line, "+") && strings.Contains(line, "|") {
			dataRows = append(dataRows, line)
		}
	}
	parts := strings.Split(dataRows[firstIndex], "|")

	speedInfo := strings.Split(strings.TrimSpace(parts[fourthIndex]), space)
	if len(speedInfo) != netSpeedPartLen {
		return common.RetError, buildHccnErrA5("port speed ",
			fmt.Errorf("length of output %v is not equal to %v", speedInfo, netSpeedPartLen))
	}
	speed, err := strconv.Atoi(speedInfo[0])
	if err != nil {
		return common.RetError, buildHccnErrA5("convert speed from string failed", err)
	}

	return speed, nil
}

func buildHccnErrA5(msg string, err error) error {
	return fmt.Errorf("get npu %s info failed,error is :%v", msg, err)
}

// GetNpuOpticalInfoNpu get npu optical info from hccn_tool
func GetNpuOpticalInfoNpu(logicID, udieID, portID int32) (map[string]string, error) {
	args := []string{"-g", "-optical", "-i", strconv.Itoa(int(logicID)), "-u",
		strconv.Itoa(int(udieID)), "-p", strconv.Itoa(int(portID))}
	// command example: hccn_tool -g -optical -i 56 -u 0 -p 4
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return nil, buildHccnErrA5("optical", err)
	}
	if !strings.Contains(outStr, "Power") {
		return map[string]string{}, buildHccnErrA5("optical", fmt.Errorf("optical info is not valid"))
	}
	lines := strings.Split(strings.TrimSpace(outStr), "\n")
	result, err := parseSecondTableColumns(lines)
	hwlog.RunLog.Debugf("logicID:%v, udiePort:%v, portID:%v optical info: %v", logicID, udieID, portID, result)
	return result, err
}

func parseSecondTableColumns(lines []string) (map[string]string, error) {
	opticalInfoMap := make(map[string]string)
	var opticalIndex []string

	tableSepCount := 0
	inDataRow := false
	hasSnrItem := false
	hasVppItem := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "+-") {
			tableSepCount++
			if tableSepCount == fifthIndex {
				inDataRow = true
			} else if tableSepCount == sixthIndex {
				break
			}
			continue
		}

		if !inDataRow {
			continue
		}
		parts := strings.Split(line, "|")
		if strings.Contains(line, "optical_") {
			opticalIndex = append(opticalIndex, strings.TrimSpace(parts[len(parts)-secondLast]))
		}
		if len(parts) <= fifthIndex {
			continue
		}
		col4 := strings.TrimSpace(parts[fourthIndex])
		col5 := strings.TrimSpace(parts[fifthIndex])
		if col4 == "" || col5 == "" || col4 == tableEmptyValue || col5 == tableEmptyValue {
			continue
		}
		isSnrItem := strings.HasPrefix(col4, OpticalHostSnrItemPrefix) ||
			strings.HasPrefix(col4, OpticalMediaSnrItemPrefix)
		isVppItem := strings.HasPrefix(col4, OpticalTxVppItemPrefix) ||
			strings.HasPrefix(col4, OpticalRxVppItemPrefix)
		if isSnrItem {
			hasSnrItem = true
		}
		if isVppItem {
			hasVppItem = true
		}
		if strings.Contains(line, "xPower") || isSnrItem || isVppItem {
			opticalInfoMap[col4] = col5
		}
	}
	opticalInfoMap["optical_index"] = strconv.Itoa(len(opticalIndex))
	if hasSnrItem {
		opticalInfoMap[OpticalTypeKey] = OpticalTypeODSP
	} else if hasVppItem {
		opticalInfoMap[OpticalTypeKey] = OpticalTypeLPO
	}
	return opticalInfoMap, nil
}

// GetNpuSerdesSnrInfo gets the raw per-lane SerDes SNR of one NPU port.
func GetNpuSerdesSnrInfo(logicID, udieID, portID int32) (map[int]uint64, error) {
	args := []string{"-g", "-serdes", "-i", strconv.Itoa(int(logicID)), "-u",
		strconv.Itoa(int(udieID)), "-p", strconv.Itoa(int(portID))}
	// command example: hccn_tool -g -serdes -i 0 -u 0 -p 4
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return nil, buildHccnErrA5("serdes snr", err)
	}
	serdesSnr, err := parseNpuSerdesSnrInfo(outStr)
	if err != nil {
		return nil, buildHccnErrA5("serdes snr", err)
	}
	return serdesSnr, nil
}

// parseNpuSerdesSnrInfo parses Lane and raw snr columns from hccn_tool serdes output.
func parseNpuSerdesSnrInfo(outStr string) (map[int]uint64, error) {
	lines := strings.Split(outStr, newLine)
	serdesSnr := make(map[int]uint64)
	tableSepCount := 0
	inDataRow := false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "+-") {
			tableSepCount++
			if tableSepCount == secondIndex {
				inDataRow = true
			} else if tableSepCount > secondIndex {
				break
			}
			continue
		}
		if !inDataRow {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) <= fifthIndex {
			continue
		}
		laneValue := strings.TrimSpace(parts[fourthIndex])
		snrValue := strings.TrimSpace(parts[fifthIndex])
		if laneValue == "" || snrValue == "" || laneValue == tableEmptyValue || snrValue == tableEmptyValue {
			continue
		}
		lane, err := strconv.Atoi(laneValue)
		if err != nil || lane < 0 {
			hwlog.RunLog.Warnf("Skip invalid serdes lane %q: err=%v", laneValue, err)
			continue
		}
		snr, err := strconv.ParseUint(snrValue, snrDecimalBase, base64)
		if err != nil {
			hwlog.RunLog.Warnf("Skip invalid serdes snr %q for lane %d: err=%v", snrValue, lane, err)
			continue
		}
		serdesSnr[lane] = snr
	}

	if !inDataRow {
		return nil, fmt.Errorf("serdes snr info is not valid")
	}
	return serdesSnr, nil
}

// GetFloatDataFromStrNpu get float data from string with space
func GetFloatDataFromStrNpu(str string) (float64, error) {
	if str == "" {
		hwlog.RunLog.Debugf("str is nil")
		return common.RetError, nil
	}
	if strings.Contains(str, naValue) || strings.Contains(str, notSupport) {
		return common.RetError, fmt.Errorf("npu optical info is not valid")
	}
	floatData, err := strconv.ParseFloat(str, base64)
	if err != nil {
		return common.RetError, err
	}
	return floatData, nil
}

// GetIntDataFromStrNpu get int data from string
func GetIntDataFromStrNpu(str string) (int, error) {
	if str == "" {
		hwlog.RunLog.Debugf("str is nil")
		return common.RetError, nil
	}
	if strings.Contains(str, naValue) || strings.Contains(str, notSupport) {
		return common.RetError, fmt.Errorf("npu optical info is not valid")
	}
	intData, err := strconv.Atoi(str)
	if err != nil {
		return common.RetError, err
	}
	return intData, nil
}

// GetNPUUbStatInfo  get npu ub stat information
func GetNPUUbStatInfo(logicID, udieID, portID int32) (map[string]string, error) {
	args := []string{"-g", "-stat", "-i", strconv.Itoa(int(logicID)), "-u", strconv.Itoa(int(udieID)),
		"-p", strconv.Itoa(int(portID))}
	// command example: hccn_tool -g -stat -i 0 -u 0 -p 4
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return nil, buildHccnErrA5("ub stat info", err)
	}
	lines := strings.Split(outStr, newLine)
	ubStatInfoMap := make(map[string]string)
	for _, line := range lines {
		ubParts := strings.Split(line, colon)
		if len(ubParts) != opticalPartLen {
			continue
		}
		ubKey := strings.TrimSpace(ubParts[0])
		ubValue := strings.TrimSpace(ubParts[1])
		ubStatInfoMap[ubKey] = ubValue
	}
	return ubStatInfoMap, nil
}

// GetIntDataFromStr get int data from string  without err info
func GetIntDataFromStr(str, dataType string) int {
	if str == "" || strings.Contains(str, naValue) || strings.Contains(str, notSupport) {
		return common.RetError
	}
	intData, err := strconv.Atoi(str)
	if err != nil {
		hwlog.RunLog.Errorf("convert %v ub data type: %v to an int number failed, err: %v", str, dataType, err)
		return common.RetError
	}
	return intData
}

// GetNpuDevNetPortInfo retrieves NPU device information and returns UdieID-PortID mapping
func GetNpuDevNetPortInfo(logicID int32) (map[int][]common.NpuDevPortInfo, error) {
	runHccnCmdMu.Lock()
	defer runHccnCmdMu.Unlock()
	args := []string{"-g", "-dev_info", "-i", strconv.Itoa(int(logicID))}
	// command example: hccn_tool -g -dev_info -i 0
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return nil, buildHccnErrA5("npu dev info", err)
	}

	// First, log the full output for debugging
	hwlog.RunLog.Debugf("Full hccn_tool output: %s", outStr)

	// Split output into lines and parse table data
	lines := strings.Split(outStr, "\n")
	result, mediaTypes, err := parseDeviceTable(lines)
	if err != nil {
		return nil, buildHccnErrA5("npu dev info", err)
	}
	cacheNpuDevPortMediaTypes(logicID, mediaTypes)

	return result, nil
}

func cacheNpuDevPortMediaTypes(logicID int32, mediaTypes map[int]map[int]string) {
	cached := make(map[int]map[int]string, len(mediaTypes))
	for dieID, ports := range mediaTypes {
		cached[dieID] = make(map[int]string, len(ports))
		for portID, mediaType := range ports {
			cached[dieID][portID] = mediaType
		}
	}
	npuDevPortMediaMu.Lock()
	defer npuDevPortMediaMu.Unlock()
	npuDevPortMediaCache[logicID] = cached
}

// GetNpuDevNetPortMediaTypes gets the cached port media types for the logicID.
func GetNpuDevNetPortMediaTypes(logicID int32) map[int]map[int]string {
	npuDevPortMediaMu.RLock()
	defer npuDevPortMediaMu.RUnlock()
	cached, ok := npuDevPortMediaCache[logicID]
	if !ok {
		return nil
	}
	mediaTypes := make(map[int]map[int]string, len(cached))
	for dieID, ports := range cached {
		mediaTypes[dieID] = make(map[int]string, len(ports))
		for portID, mediaType := range ports {
			mediaTypes[dieID][portID] = mediaType
		}
	}
	return mediaTypes
}

// parseDeviceTable processes device information table and returns UdieID-PortID mapping together with Media Type.
func parseDeviceTable(lines []string) (map[int][]common.NpuDevPortInfo, map[int]map[int]string, error) {
	result := make(map[int][]common.NpuDevPortInfo)
	mediaTypes := make(map[int]map[int]string)
	isInTable := false
	separatorCount := 0

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			continue // Skip empty lines
		}

		// Handle table separator lines
		if strings.HasPrefix(trimmedLine, "+-") {
			separatorCount++
			// separatorCount==2 means we've passed the header separator, now in data area
			if separatorCount == secondIndex {
				isInTable = true
			} else if separatorCount == threePart {
				hwlog.RunLog.Debugf("Found end of first table, stopping parsing")
				break
			}
			continue
		}

		// Process table data lines
		if !isInTable || !strings.HasPrefix(trimmedLine, "|") {
			continue
		}

		// Parse device row data
		udiePort, err := parseNpuDevPortRow(trimmedLine)
		if err != nil {
			hwlog.RunLog.Warnf("Skipping invalid row: %s", trimmedLine)
			continue
		}
		result[udiePort.UDieId] = append(result[udiePort.UDieId], common.NpuDevPortInfo{
			PortID:     udiePort.PortID,
			PortType:   udiePort.PortType,
			LinkStatus: udiePort.LinkStatus,
		})
		mediaType := udiePort.MediaType
		if mediaType != "" {
			if mediaTypes[udiePort.UDieId] == nil {
				mediaTypes[udiePort.UDieId] = make(map[int]string)
			}
			mediaTypes[udiePort.UDieId][udiePort.PortID] = mediaType
		}
	}

	if len(result) == 0 {
		return nil, nil, fmt.Errorf("failed to parse any valid data rows")
	}
	return result, mediaTypes, nil
}

// parseDeviceRow extracts and validates UdieID and PortID from a single table row
func parseDeviceRow(trimmedLine string) (int, int, error) {
	// Extract columns from table row
	rowData := strings.TrimPrefix(trimmedLine, "|")
	rowData = strings.TrimSuffix(rowData, "|")
	columns := strings.Split(rowData, "|")
	for i, col := range columns {
		columns[i] = strings.TrimSpace(col)
	}

	// Validate columns
	if len(columns) < secondIndex || columns[0] == "" || columns[1] == "" {
		return 0, 0, fmt.Errorf("insufficient or empty columns")
	}

	// Convert to integers
	uDieID, err := strconv.Atoi(columns[0])
	if err != nil {
		return 0, 0, err
	}
	portID, err := strconv.Atoi(columns[1])
	if err != nil {
		return 0, 0, err
	}

	return uDieID, portID, nil
}

// GetAllUBports get all UB ports info
func GetAllUBports(logicID int32) ([]common.UBPort, error) {
	runHccnCmdMu.Lock()
	defer runHccnCmdMu.Unlock()
	args := []string{"-g", "-dev_info", "-i", strconv.Itoa(int(logicID))}
	// command example: hccn_tool -g -dev_info -i 0
	// output example:
	// +--------+--------+--------+----------+-------------+------------+
	// | UdieID | PortID | Speed  | PortType | Link Status | Media Type |
	// +--------+--------+--------+----------+-------------+------------+
	// | 0      | 4      | 200    | ETH      | DOWN        | Electrical |
	// +--------+--------+--------+----------+-------------+------------+
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return nil, buildHccnErrA5("npu dev info", err)
	}

	// First, log the full output for debugging
	hwlog.RunLog.Debugf("Full hccn_tool output: %s", outStr)

	// Split output into lines and parse table data
	lines := strings.Split(outStr, "\n")
	UBports, err := getAllUBPortsFromHccnLines(lines)
	if err != nil {
		return nil, buildHccnErrA5("npu dev info", err)
	}
	return UBports, nil
}

// getAllUBPortsFromHccnLines parses UB port information from hccn_tool output
func getAllUBPortsFromHccnLines(lines []string) ([]common.UBPort, error) {
	isInTable := false
	separatorCount := 0
	UBports := make([]common.UBPort, 0)
	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			// Skip empty lines
			continue
		}

		// Handle table separator lines
		if strings.HasPrefix(trimmedLine, "+-") {
			separatorCount++
			if separatorCount == firstIndex {
				isInTable = true
			} else if separatorCount == threePart {
				hwlog.RunLog.Debugf("Found end of first table, stopping parsing")
				break
			}
			continue
		}

		// Process table data lines
		if !isInTable || !strings.HasPrefix(trimmedLine, "|") {
			continue
		}
		// Skip header row
		lineLower := strings.ToLower(trimmedLine)
		if strings.Contains(lineLower, strings.ToLower(LinkDown)) ||
			strings.Contains(lineLower, strings.ToLower(LinkUp)) {
			// Parse device row data
			ubPort, err := parseNpuDevPortRow(trimmedLine)
			if err != nil {
				hwlog.RunLog.Warnf("Skipping invalid row: %s", trimmedLine)
				return make([]common.UBPort, 0), err
			}
			UBports = append(UBports, ubPort)
		}
	}
	return UBports, nil
}

// parseNpuDevPortRow parses one row of the hccn_tool dev_info table, including the optional Media Type column.
func parseNpuDevPortRow(trimmedLine string) (common.UBPort, error) {
	// Extract columns from table row
	rowData := strings.TrimPrefix(trimmedLine, "|")
	rowData = strings.TrimSuffix(rowData, "|")
	columns := strings.Split(rowData, "|")
	for i, col := range columns {
		columns[i] = strings.TrimSpace(col)
	}

	// Validate columns
	if len(columns) < fifthIndex || columns[threePart] == "" || columns[fourthIndex] == "" {
		return common.UBPort{}, fmt.Errorf("insufficient or empty columns")
	}
	UDieID, err := strconv.Atoi(columns[0])
	if err != nil {
		return common.UBPort{}, fmt.Errorf("failed to parse udieID: %s", columns[0])
	}
	PortID, err := strconv.Atoi(columns[1])
	if err != nil {
		return common.UBPort{}, fmt.Errorf("failed to parse portID: %s", columns[1])
	}
	mediaType := ""
	if len(columns) > fifthIndex {
		mediaType = columns[fifthIndex]
	}
	return common.UBPort{
		UDieId:     UDieID,
		PortID:     PortID,
		PortType:   columns[threePart],
		LinkStatus: columns[fourthIndex],
		MediaType:  mediaType,
	}, nil
}

// GetUBPortInfo exec "hccn_tool -g -port_info -i <logicID> -u <udieID> -p <portID>" to get UB port info
func GetUBPortInfo(logicID, udieID, portID int32) (map[string]string, error) {
	args := []string{"-g", "-port_info", "-i", strconv.Itoa(int(logicID)), "-u", strconv.Itoa(int(udieID)),
		"-p", strconv.Itoa(int(portID))}
	// command example: hccn_tool -g -port_info -i 0 -u 0 -p 4
	outStr, err := getInfoFromHccnTool(args...)
	if err != nil {
		return nil, buildHccnErrA5("port info", err)
	}
	lines := strings.Split(outStr, newLine)
	portInfoMap := make(map[string]string)
	for _, line := range lines {
		infoParts := strings.Split(line, colon)
		if len(infoParts) != opticalPartLen {
			continue
		}
		portInfoMap[strings.TrimSpace(infoParts[0])] = strings.TrimSpace(infoParts[1])
	}
	return portInfoMap, nil
}

// IsUBPortEnabled checks whether the UB port is enabled (wired) via port_info.
// A port is enabled when port_enable is on, which means the port is wired. dev_info reports
// unwired ports as DOWN as well, so port_enable is used to exclude them from the real linkdown count.
func IsUBPortEnabled(logicID, udieID, portID int32) (bool, error) {
	portInfo, err := GetUBPortInfo(logicID, udieID, portID)
	if err != nil {
		return false, err
	}
	return portInfo[portEnableKey] == portEnableOn, nil
}

func isUBPortEnabled(phyID, udieID, portID int32) bool {
	portKey := strconv.Itoa(int(udieID)) + ":" + strconv.Itoa(int(portID))
	if cached, ok := ubPortEnabledCache[phyID]; ok {
		if enabled, exist := cached[portKey]; exist {
			return enabled
		}
	}
	enabled, err := IsUBPortEnabled(phyID, udieID, portID)
	if err != nil {
		hwlog.RunLog.Errorf("get device %d port(u:%d,p:%d) enable status failed, err: %v, "+
			"treat it as enabled by default", phyID, udieID, portID, err)
		return true
	}
	if ubPortEnabledCache[phyID] == nil {
		ubPortEnabledCache[phyID] = make(map[string]bool)
	}
	ubPortEnabledCache[phyID][portKey] = enabled
	if !enabled {
		hwlog.RunLog.Debugf("device %d port(u:%d,p:%d) is not enabled (unwired), "+
			"exclude it from UB port down count", phyID, udieID, portID)
	}
	return enabled
}

// GetUBPortsDownSnapshot gets all UB ports and counts down ports by PortType.
// It returns a UBPortsDownSnapshot with BoundingDownCnt for UBoE ports
// and UBDownCnt for UB ports (excluding disabled/unwired ports)
func GetUBPortsDownSnapshot(phyID int32) (common.UBPortsDownSnapshot, error) {
	ports, err := GetAllUBports(phyID)
	if err != nil {
		hwlog.RunLog.Errorf("get device %d UB ports failed, err: %v", phyID, err)
		return common.UBPortsDownSnapshot{}, err
	}
	snapshot := common.UBPortsDownSnapshot{}
	for _, port := range ports {
		if port.LinkStatus != LinkDown {
			continue
		}
		switch port.PortType {
		case BondingPortName:
			snapshot.BondingDownCnt++
		case UBPortName:
			if !isUBPortEnabled(phyID, int32(port.UDieId), int32(port.PortID)) {
				continue
			}
			snapshot.UBDownCnt++
		}
	}
	return snapshot, nil
}
