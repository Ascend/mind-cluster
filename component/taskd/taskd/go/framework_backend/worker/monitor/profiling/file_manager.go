/* Copyright 2025 Huawei Technologies Co., Ltd.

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

// Package profiling contains functions that support dynamically collecting profiling data
package profiling

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"sync/atomic"
	"time"

	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
	"taskd/common/constant"
)

var PreExiting atomic.Bool

// GlobalRankId is the global rank id pass in by python api
var GlobalRankId int

// diskUsageUpperlimitMB is the  ProfilingBaseDir total upper limit containing all  jobs
var diskUsageUpperLimitMB = constant.DefaultDiskUpperLimitInMB

const parallelGroupFileName = "parallel_group.json"

var maxProfilingFileNum = constant.DefaultMaxProfilingFileNums

const maxProfilingDirNum = 100
const maxFileNumMultiplier = 2

// SetUsageUpperLimit is the ProfilingBaseDir total upper limit containing all jobs
func SetUsageUpperLimit(upperLimitInMB int) {
	diskUsageUpperLimitMB = upperLimitInMB
	maxProfilingFileNum = diskUsageUpperLimitMB /
		(constant.SizeLimitPerProfilingFile / constant.BytesPerMB) * maxFileNumMultiplier
}

// SaveProfilingDataIntoFile save current profiling data to file
func SaveProfilingDataIntoFile(rank int) error {
	// read slice lengths under the same locks the writers use to avoid data race
	markLen, apiLen, kernelLen := profilingRecordLens()
	if markLen == 0 && apiLen == 0 && kernelLen == 0 {
		hwlog.RunLog.Debug("Profiling Records is all empty, will do nothing")
		return nil
	}
	savePath, err := getCurrentSavePath(rank)
	if err != nil {
		hwlog.RunLog.Errorf("failed to get profiling saving path, err: %s", err.Error())
		return err
	}
	newestFileName, err := getNewestFileName(savePath)
	if err != nil {
		hwlog.RunLog.Errorf("failed to get newest file to write profiling data,err: %s", err.Error())
		return fmt.Errorf("failed to get newest file to write profiling data,err: %s", err.Error())
	}
	fileName := path.Join(savePath, newestFileName)
	hwlog.RunLog.Debugf("rank:%v,the save fileName is %s", GlobalRankId, fileName)
	if ok, _ := utils.IsSoftlink(fileName); ok {
		hwlog.RunLog.Errorf("save file is symlink, fileName:%s", fileName)
		return fmt.Errorf("save file is symlink, fileName:%s", fileName)
	}
	file, err := os.OpenFile(fileName, os.O_WRONLY|os.O_APPEND|os.O_CREATE, constant.ProfilingFileMode)
	if err != nil {
		hwlog.RunLog.Errorf("failed to open save file, err:%s", err)
		return err
	}
	defer file.Close()
	hwlog.RunLog.Debugf("rank:%v,start to write profiling data", GlobalRankId)
	if err = saveProfileFile(file); err != nil {
		return err
	}
	hwlog.RunLog.Debugf("finished write profiling file for rank:%d", rank)
	return nil
}

func getNewestFileName(filePath string) (string, error) {
	entries, err := os.ReadDir(filePath)
	if err != nil {
		return "", err
	}
	var latestTime int64 = -1
	fileNums := 0
	var latestFileName = ""
	for _, entry := range entries {
		fileNums += 1
		if fileNums > maxProfilingFileNum {
			return "", fmt.Errorf("profiling file num %d exceeds max %d", fileNums, maxProfilingFileNum)
		}
		if entry.IsDir() {
			continue
		}
		fileName := entry.Name()
		// convert filename to timestamp
		timeStr := fileName
		timestamp, err := strconv.ParseInt(timeStr, constant.TenBase, constant.BitSize64)
		if err != nil {
			continue
		}
		if timestamp > latestTime {
			latestTime = timestamp
			latestFileName = fileName
		}
	}
	if latestFileName == "" {
		return fmt.Sprintf("%d", time.Now().Unix()), nil
	}
	overSized, err := isFileOver10MB(path.Join(filePath, latestFileName))
	if err != nil {
		return "", err
	}
	if !overSized {
		return latestFileName, nil
	}
	return fmt.Sprintf("%d", time.Now().Unix()), nil
}

func isFileOver10MB(filePath string) (bool, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return false, err
	}
	size := fileInfo.Size()
	return size > constant.SizeLimitPerProfilingFile, nil
}

func saveProfileFile(file *os.File) error {
	// marshal all profilingRecords to json
	hwlog.RunLog.Debugf("rank:%v,will stat to save file", GlobalRankId)
	recordsBytes := writeToBytes()
	hwlog.RunLog.Debugf("rank:%v, finished to unmarsh marker to string at:%v", GlobalRankId, time.Now())
	if err := writeLongStringToFileWithBuffer(file, recordsBytes); err != nil {
		hwlog.RunLog.Errorf("Error writing to file: %s", err.Error())
		return err
	}
	hwlog.RunLog.Debugf("Data successfully written to %s, will try to rename file to indicate wrote", file.Name())
	return nil
}

// writeLongStringToFileWithBuffer writes a string into file with a timeout
func writeLongStringToFileWithBuffer(file *os.File, bytes []byte) error {
	writer := bufio.NewWriter(file)
	count, err := writer.Write(bytes)
	if err != nil {
		hwlog.RunLog.Errorf("Error writing to buffer: %s", err.Error())
		return err
	}

	if count < len(bytes) {
		hwlog.RunLog.Warn("the writer count is less than len bytes")
	}

	if err := writer.Flush(); err != nil {
		hwlog.RunLog.Errorf("Error flushing buffer to file: %s", err.Error())
		return err
	}
	return nil
}

func writeToBytes() []byte {
	var buffer bytes.Buffer
	// compute estimated size under the same locks the writers use to avoid data race
	markLen, apiLen, kernelLen := profilingRecordLens()
	estimatedSize := (markLen + apiLen + kernelLen) * constant.DefaultRecordLength
	if estimatedSize < constant.LeastBufferSize { // 最小预分配4KB
		estimatedSize = constant.LeastBufferSize
	}
	buffer.Grow(estimatedSize)
	constant.MuProfilingRecords.Lock()
	defer constant.MuProfilingRecords.Unlock()
	for _, v := range ProfileRecordsMark {
		buffer.Write(v.Marshal())
		buffer.WriteByte(constant.LineSeperator)
	}
	ProfileRecordsMark = make([]MsptiActivityMark, 0)

	for _, v := range ProfileRecordsApi {
		buffer.Write(v.Marshal())
		buffer.WriteByte(constant.LineSeperator)
	}
	ProfileRecordsApi = make([]MsptiActivityApi, 0)

	for _, v := range ProfileRecordsKernel {
		buffer.Write(v.Marshal())
		buffer.WriteByte(constant.LineSeperator)
	}
	ProfileRecordsKernel = make([]MsptiActivityKernel, 0)
	return buffer.Bytes()
}

// SavePathTimeStamp the timestamp of current rank in case of env MINDX_TASK_ID not exist
var SavePathTimeStamp int

func getCurrentSavePath(rank int) (string, error) {
	// rank should be pass in by user python script, for example dist.get_rank in pytorch
	uid := os.Getenv(constant.TaskUidKey)
	// fault tolerance，if pg id not found, use default_task_id
	if uid == "" {
		if SavePathTimeStamp == 0 {
			SavePathTimeStamp = int(time.Now().Unix())
			uid = "default_task_id_" + strconv.Itoa(SavePathTimeStamp)
		} else {
			uid = "default_task_id_" + strconv.Itoa(SavePathTimeStamp)
		}
	}
	rankPath := path.Join(constant.ProfilingBaseDir, uid, strconv.Itoa(rank))
	if len(rankPath) > constant.PathLengthLimit {
		return "", errors.New("path is too long, will not create it")
	}
	// non-sensitive data
	if ok, _ := utils.IsSoftlink(rankPath); ok {
		return "", fmt.Errorf("rankPath is symlink, path:%s", rankPath)
	}
	if err := os.MkdirAll(rankPath, constant.ProfilingDirMode); err != nil {
		hwlog.RunLog.Error(err)
		return "", err
	}
	return rankPath, nil
}

// getDirSizeInMB will return specific dir size in MB
func getDirSizeInMB(path string) (float64, error) {
	var size int64
	fileNums := 0
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		fileNums += 1
		if fileNums > maxProfilingFileNum {
			hwlog.RunLog.Warnf("profiling file num %d exceeds max %d", fileNums, maxProfilingFileNum)
			size = int64(diskUsageUpperLimitMB)*constant.BytesPerMB + 1
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	if err != nil {
		return 0, err
	}

	// convert bytes to MB
	sizeMB := float64(size) / constant.BytesPerMB
	return sizeMB, nil
}

// getProfileFiles get all profiling files
func getProfileFiles(jobDir string) ([]os.FileInfo, error) {
	files, err := ioutil.ReadDir(jobDir + "/" + strconv.Itoa(GlobalRankId))
	if err != nil {
		return nil, err
	}
	fileNums := 0
	// filter out files
	var profileFile []os.FileInfo
	for _, file := range files {
		fileNums += 1
		if fileNums > maxProfilingFileNum {
			hwlog.RunLog.Warnf("profiling file num %d exceeds max %d", fileNums, maxProfilingFileNum)
			break
		}
		if !file.IsDir() {
			profileFile = append(profileFile, file)
		}
	}
	// sort by mod time
	sort.Slice(profileFile, func(i, j int) bool {
		return profileFile[i].ModTime().Before(profileFile[j].ModTime())
	})
	return profileFile, nil
}

// deleteOldestFileForEachRank delete the oldest file of each job by ModTime
func deleteOldestFileForEachRank(jobDir string) error {
	// get all the profiling files of one job, and return its files by modtime
	profileFiles, err := getProfileFiles(jobDir)
	if err != nil {
		return err
	}
	if len(profileFiles) == 0 {
		hwlog.RunLog.Infof("No profiling files found in %s", jobDir)
		return nil
	}
	// deleting the oldest profile file
	// each time will delete 20% of the profile files
	for i := 0; i < len(profileFiles)/constant.NumberOfParts && len(profileFiles) > constant.MinProfilingFileNum; i++ {
		oldestFilePath := filepath.Join(jobDir, strconv.Itoa(GlobalRankId),
			profileFiles[i].Name())
		if profileFiles[i].Name() == parallelGroupFileName {
			continue
		}
		hwlog.RunLog.Infof("oldestFilePath:%s,fileName:%s", oldestFilePath, profileFiles[i].Name())
		if _, err := os.Stat(oldestFilePath); os.IsNotExist(err) {
			hwlog.RunLog.Errorf("file %s dose not exist", oldestFilePath)
			continue
		}
		err := os.Remove(oldestFilePath)
		if err != nil {
			hwlog.RunLog.Errorf("failed to delete file %s, err: %v", oldestFilePath, err)
		}
	}
	return nil
}

// ManageSaveProfiling is the main function for manage saving profiling files
func ManageSaveProfiling(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			hwlog.RunLog.Errorf("manager of saving all profiling files has paniced, err: %v", r)
			fmt.Printf("[ERROR] %s manager of saving all profiling files has paniced, err: %v\n", time.Now(), r)
		}
	}()
	hwlog.RunLog.Info("start to watch for ManageSaveProfiling")
	for {
		select {
		case <-ctx.Done():
			hwlog.RunLog.Warn("manage profiling disk usage received exit signal")
			return
		default:
			if err := SaveProfilingDataIntoFile(GlobalRankId); err != nil {
				hwlog.RunLog.Errorf("failed to save profiling, error: %v", err)
			}
			if PreExiting.Load() {
				hwlog.RunLog.Info("worker process prepare exit, " +
					"don't allow flush activity avoid unexpected crash")
				return
			}
			if err := FlushAllActivity(); err != nil {
				hwlog.RunLog.Errorf("failed to flush profiling data,err: %s", err.Error())
			}
			time.Sleep(constant.CheckProfilingCacheInterval)
		}
	}
}

// ManageProfilingDiskUsage when the dir usage is more than guage, will delete the oldest file
func ManageProfilingDiskUsage(baseDir string, ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			hwlog.RunLog.Errorf("manager of disk usage has paniced, err: %v", r)
			fmt.Printf("[ERROR] %s manager of disk usage has paniced, err: %v\n", time.Now(), r)
		}
	}()
	hwlog.RunLog.Infof("start to watch for ManageProfilingDiskUsage")
	for {
		select {
		case <-ctx.Done():
			hwlog.RunLog.Warn("manage profiling disk usage received exit signal")
			return
		default:
			// "/user/cluster-info/profiling"
			usedSize, err := getDirSizeInMB(baseDir)
			if err != nil {
				hwlog.RunLog.Errorf("failed to get dir[%s] disk size, err:%s", baseDir, err.Error())
				time.Sleep(constant.DiskUsageCheckInterval * time.Second)
				continue
			}
			if usedSize > float64(diskUsageUpperLimitMB) {
				dealWithDiskUsage(baseDir, usedSize)
			} else {
				hwlog.RunLog.Debugf("rank:%d, disk usage is under threshold, no deletion necessary", GlobalRankId)
			}
			time.Sleep(constant.DiskUsageCheckInterval * time.Second)
		}
	}
}

func dealWithDiskUsage(baseDir string, usedSize float64) {
	hwlog.RunLog.Infof("path %s has used %d MB", baseDir, int(usedSize))
	// walk all job-uid dir
	jobDirs, err := ioutil.ReadDir(baseDir)
	if err != nil {
		hwlog.RunLog.Errorf("failed to read base directory: %s", err.Error())
		return
	}
	fileNums := 0
	for _, jobDir := range jobDirs {
		fileNums += 1
		if fileNums > maxProfilingDirNum {
			hwlog.RunLog.Warnf("profiling dir num %d exceeds max %d", fileNums, maxProfilingDirNum)
			break
		}
		if jobDir.IsDir() {
			jobDirPath := filepath.Join(baseDir, jobDir.Name())
			err := deleteOldestFileForEachRank(jobDirPath)
			if err != nil {
				hwlog.RunLog.Debugf("Failed to delete oldest step in %s: %s", jobDirPath, err.Error())
			}
		}
	}
}
