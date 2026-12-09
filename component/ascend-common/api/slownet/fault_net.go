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

// Package slownet for net fault detect common
package slownet

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
)

const (
	rasNetRootPathKey = "RAS_NET_ROOT_PATH"
	netFaultSubPath   = "cluster"
	detectConf        = "cathelper.conf"
)

// ErrRasNetRootPathNotSet means the optional slow network diagnosis feature is not enabled,
// i.e. RAS_NET_ROOT_PATH is not configured. Callers should treat it as disabled, not failed.
var ErrRasNetRootPathNotSet = errors.New("env " + rasNetRootPathKey +
	" not exists, please config it before starting")

// GetRasNetRootPath get ras net fault detect root path from env
func GetRasNetRootPath() (string, error) {
	rootPath := os.Getenv(rasNetRootPathKey)
	if len(rootPath) == 0 {
		return "", ErrRasNetRootPathNotSet
	}
	if !utils.IsDir(rootPath) {
		return "", fmt.Errorf("env %s=%s, which is not dir", rasNetRootPathKey, rootPath)
	}
	safeRootPath, err := utils.CheckPath(rootPath)
	if err != nil {
		return "", fmt.Errorf("env %s=%s, which is invalid, err: %v", rasNetRootPathKey, rootPath, err)
	}
	return safeRootPath, nil
}

// GetPingListFilePath get ping list task info file for ping mesh
func GetPingListFilePath(superPodId, serverIndex string) (string, error) {
	rootPath, err := GetRasNetRootPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(rootPath, netFaultSubPath, fmt.Sprintf("super-pod-%s", superPodId),
		fmt.Sprintf("ping_list_%s.json", serverIndex)), nil
}

// GetSuperPodInfoFilePath get super pod info file path
func GetSuperPodInfoFilePath(superPodID, superPodPrefix string) (string, error) {
	rootPath, err := GetRasNetRootPath()
	if err != nil {
		return "", err
	}
	superPodPathName := fmt.Sprintf("%s-%s", superPodPrefix, superPodID)
	fileName := fmt.Sprintf("%s.json", superPodPathName)
	filePath := filepath.Join(rootPath, netFaultSubPath, superPodPathName, fileName)
	if _, errInfo := utils.CheckPath(filePath); errInfo != nil {
		hwlog.RunLog.Errorf("file path is invalid, err: %v", errInfo)
		return "", errInfo
	}
	return filePath, nil
}

// GetConfigPathForDetect the config path for network fault detect so
func GetConfigPathForDetect(superPodId string) (string, error) {
	rasNetRootPath, err := GetRasNetRootPath()
	if err != nil {
		return "", err
	}
	confPath := filepath.Join(rasNetRootPath, netFaultSubPath, fmt.Sprintf("super-pod-%s", superPodId), detectConf)
	if _, errInfo := utils.CheckPath(confPath); errInfo != nil {
		hwlog.RunLog.Errorf("file path is invalid, err: %v", errInfo)
		return "", errInfo
	}
	return confPath, nil
}
