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

// Package publicfault funcs about file for public fault
package publicfault

import (
	"context"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"

	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
	"clusterd/pkg/common/constant"
	"clusterd/pkg/domain/publicfault"
)

// WatchPubFaultCustomFile watch file /user1/mindx-dl/clusterd/publicCustomization.json
func WatchPubFaultCustomFile(ctx context.Context) {
	watcher, err := utils.GetFileWatcherChan(filepath.Dir(constant.
		PubFaultCustomizationPath))
	if err != nil {
		hwlog.RunLog.Errorf("get file watcher chan failed, error: %v", err)
		return
	}
	defer func() {
		err = watcher.Close()
		if err != nil {
			hwlog.RunLog.Errorf("close file watcher failed, error: %v", err)
		}
	}()

	for {
		select {
		case _, ok := <-ctx.Done():
			if !ok {
				hwlog.RunLog.Info("stop signal channel closed")
			}
			hwlog.RunLog.Infof("listen file <%s> stop", constant.PubFaultCustomizationName)
			return
		case event, ok := <-watcher.Events():
			if !ok {
				hwlog.RunLog.Error("event channel is closed")
				return
			}
			if event.Name != constant.PubFaultCustomizationPath {
				continue
			}
			hwlog.RunLog.Infof("watch file %s event: %v", constant.PubFaultCustomizationName, event)
			if event.Op&fsnotify.Create == fsnotify.Create || event.Op&fsnotify.Write == fsnotify.Write ||
				event.Op&fsnotify.Chmod == fsnotify.Chmod {
				hwlog.RunLog.Infof("start trying load public fault config from file %s",
					constant.PubFaultCustomizationName)
				tryLoadPubFaultCfgFromFile()
			}
			if event.Op&fsnotify.Remove == fsnotify.Remove || event.Op&fsnotify.Rename == fsnotify.Rename {
				hwlog.RunLog.Infof("start trying load public fault config from file %s",
					constant.PubFaultCodeFileName)
				publicfault.LoadPubFaultCfgFromFile(constant.PubFaultCodeFilePath)
			}
			UpdateLimiter()
		case watchErr, ok := <-watcher.Errors():
			if !ok {
				hwlog.RunLog.Error("error channel is closed")
				return
			}
			hwlog.RunLog.Errorf("watch file %s failed, error: %v", constant.PubFaultCustomizationName, watchErr)
		}
	}
}

// if load new file failed, use original configuration
func tryLoadPubFaultCfgFromFile() {
	const retryTime = 3
	var loadSuc bool
	for i := 0; i < retryTime; i++ {
		if err := publicfault.LoadPubFaultCfgFromFile(constant.PubFaultCustomizationPath); err == nil {
			loadSuc = true
			break
		}
		time.Sleep(1 * time.Second)
	}
	if !loadSuc {
		hwlog.RunLog.Warnf("load fault config from <%s> failed, begin load from <%s>",
			constant.PubFaultCustomizationName, constant.PubFaultCodeFileName)
		if err := publicfault.LoadPubFaultCfgFromFile(constant.PubFaultCodeFilePath); err != nil {
			hwlog.RunLog.Errorf("load from <%s> failed, error: %v", constant.PubFaultCodeFileName, err)
			return
		}
	}
}
