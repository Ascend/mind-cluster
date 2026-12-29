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

package dpu

import (
	"fmt"
	"os"
	"path/filepath"

	"strconv"
	"strings"

	"ascend-common/common-utils/hwlog"
)

func readNUMANode(deviceDir, ibDeviceName string) (int, error) {
	candidates := []string{
		filepath.Join(deviceDir, "infiniband", ibDeviceName, "device", "numa"),
		filepath.Join("/sys/class/infiniband", ibDeviceName, "device", "numa"),
	}
	for _, path := range candidates {
		node, found, err := readNUMAValue(path)
		if err != nil {
			return -1, fmt.Errorf("read NUMA node from %s: %w", path, err)
		}
		if found {
			return node, nil
		}
	}
	hwlog.RunLog.Warnf("DPU NUMA node not reported: UBID=%s, paths=%v", filepath.Base(deviceDir), candidates)
	return -1, nil
}

func readNUMAValue(path string) (int, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	node, err := strconv.ParseInt(strings.TrimSpace(string(data)), 0, 32)
	if err != nil {
		return 0, false, fmt.Errorf("parse NUMA node from %s: %w", path, err)
	}
	if node < 0 {
		return 0, false, nil
	}
	return int(node), true, nil
}
