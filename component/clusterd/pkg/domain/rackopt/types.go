// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.

// Package rackopt provides super pod rack and virtual rack collection.
package rackopt

import (
	"k8s.io/apimachinery/pkg/util/sets"

	"clusterd/pkg/common/constant"
)

// Npu is the NPU entry in the input JSON consumed by the Python optimizer.
type Npu struct {
	NpuId     int  `json:"npuId"`
	GroupId   int  `json:"groupId"`
	Healthy   bool `json:"healthy"`
	Allocated bool `json:"allocated"`
}

// Server is the server entry in a rack.
type Server struct {
	ServerId int    `json:"serverId"`
	NodeName string `json:"nodeName"`
	RackId   string `json:"rackId"`
	Healthy  bool   `json:"healthy"`
	NpuList  []Npu  `json:"npuList"`
}

// Rack is the physical rack entry.
type Rack struct {
	RackId     string   `json:"rackId"`
	ServerList []Server `json:"serverList"`
}

// ServerRef is a lightweight server reference used inside a virtual rack.
type ServerRef struct {
	ServerId int    `json:"serverId"`
	NodeName string `json:"nodeName"`
}

// VirtualRack is a virtual rack (ra-block).
type VirtualRack struct {
	VirtualRackId      int              `json:"virtualRackId"`
	Size               int              `json:"size"`
	OriginalRackId     string           `json:"originalRackId"`
	OriginalServers    []ServerRef      `json:"originalServers"`
	OriginalNpuMapping map[string][]int `json:"originalNpuMapping"`
}

// Job is the job entry that participates in virtual rack migration.
type Job struct {
	JobId           string        `json:"jobId"`
	JobName         string        `json:"jobName"`
	Namespace       string        `json:"namespace"`
	RaBlock         int           `json:"raBlock"`
	VirtualRackList []VirtualRack `json:"virtualRackList"`
}

// SuperPodRackInfo is the root input JSON for the Python optimizer.
type SuperPodRackInfo struct {
	SuperPodId string `json:"superPodId"`
	RackList   []Rack `json:"rackList"`
	JobList    []Job  `json:"jobList"`
}

// nodeLocation maps a node to its physical rack id and server index.
type nodeLocation struct {
	rackID      string
	serverIndex string
}

// healthIndex caches the three fault CMs indexed by node name.
type healthIndex struct {
	nodeByNode      map[string]*constant.NodeInfo
	switchByNode    map[string]*constant.SwitchInfo
	unhealthyByNode map[string]sets.String
}

// virtualRackBuilder accumulates the pods of a single virtual rack.
type virtualRackBuilder struct {
	virtualRackID int
	pods          []virtualRackPod
}

type virtualRackPod struct {
	rankIndex   int
	nodeName    string
	serverIndex string
	rackID      string
	phyIds      []int
}
