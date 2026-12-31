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

// Package common a series of common function
package common

import "ascend-common/api"

const (
	// DefaultRackID default rack id -1
	DefaultRackID = -1
	// Ascend910A5 ascend 910A5 chip
	Ascend910A5 = "Ascend910A5"
	// Ascend960 is the Ascend 960 device type
	Ascend960 = api.Ascend960
	// RackIdAbnormal represents rack id abnormal value
	RackIdAbnormal = -2
	// SuperPodTypeAbnormal represents super pod type abnormal value for A5
	SuperPodTypeAbnormal = 0
	// DevA5 is A5 device type
	DevA5 = "A5"
)

const (
	// A5300IBoardId board id of 300I A5 with chip specification 1
	A5300IBoardId = 0x1a
	// A5300IBoardId2 board id of 300I A5 with chip specification 2
	A5300IBoardId2 = 0x1b
	// A5300IMainBoardId board id of 300I A5 MainBoard
	A5300IMainBoardId = 0x68
	// A5300I4PMainBoardId board id of 300I A5 4P MainBoard
	A5300I4PMainBoardId = 0x6c
	// A5300ICardName 300I A5 card name
	A5300ICardName = "300I-Atlas350"
	// A54P300ICardName 300I A5 4P card name
	A54P300ICardName = "300I-Atlas350-4p"
)

const (
	// TopologyRefreshTime per 30 second refresh
	TopologyRefreshTime = 30
	// PingMeshConfigCm the pingmesh config map name
	PingMeshConfigCm = "pingmesh-config"
	// RasGlobalKey one of the key of pingmesh config
	RasGlobalKey = "global"
	// RasNetDetectOnStr the string of detect on
	RasNetDetectOnStr = "on"
	// RasNetDetectOffStr the string of detect off
	RasNetDetectOffStr = "off"
	// Server8PTopoPath 8p server topo path
	Server8PTopoPath = "/usr/local/Ascend/driver/topo/950/atlas_850_1.json"
	// Pod1DTopoPath 1d pod topo path
	Pod1DTopoPath = "/usr/local/Ascend/driver/topo/950/atlas_950_1.json"
	// Server16PTopoPath 16p server topo path
	Server16PTopoPath = "/usr/local/Ascend/driver/topo/950/atlas_850_2.json"
	// Card1PTopoPath 1p card topo path
	Card1PTopoPath = "/usr/local/Ascend/driver/topo/950/atlas_350_1.json"
	// Card4PTopoPath 4p card topo path
	Card4PTopoPath = "/usr/local/Ascend/driver/topo/950/atlas_350_3.json"
	// HcclTopoFilePathKey HcclTopoFilePath key
	HcclTopoFilePathKey = "HCCL_TOPO_FILE_PATH"
	// PhyLimit phy limit
	PhyLimit = 144
	// PhyLowerLimit phy lower limit
	PhyLowerLimit = 0
	// LogicUpperLimit logic upper limit
	LogicUpperLimit = 212
	// LogicLowerLimit logic lower limit
	LogicLowerLimit = 181
	// PhyPortNumPerDie phy port num per die
	PhyPortNumPerDie = 9
	// LogicPortNumPerDie logic port num per die
	LogicPortNumPerDie = 2
	// DieNumPerDev die num per dev
	DieNumPerDev = 2
	// Peer2Net peer 2 net
	Peer2Net = "PEER2NET"
)

const (
	// ProductTypeServer server
	ProductTypeServer = 0
	// ProductType1D 1d type
	ProductType1D = 1
	// ProductType16PServer 16p
	ProductType16PServer = 3
	// ProductTypeCard1p standard 1p
	ProductType1PCard = 5
	// ProductTypeCard4p standard 4p
	ProductType4PCard = 6
	// ProductType960Pod Ascend960 POD
	ProductType960Pod = 15
	// ProductType960PodTurbo Ascend960 POD (Turbo)
	ProductType960PodTurbo = 16
	// ProductType960PodKVU Ascend960 POD (KVU)
	ProductType960PodKVU = 23
	// ProductType960Server5809s Ascend960 SERVER (connecting to 5809s switch)
	ProductType960Server5809s = 18
	// InvalidFeValue represents an invalid FE value used for initialization.
	InvalidFeValue = -1
	// UrmaFeId0 for level 1
	UrmaFeId0 = 0
	// UrmaFeId1 for level 0
	UrmaFeId1 = 1
	// UrmaFeId2 for level 1
	UrmaFeId2 = 2
	// UrmaFeId3 for level 2 ubg
	UrmaFeId3 = 3
	// UrmaFeId4 identifies URMA function entity 4.
	UrmaFeId4 = 4
	// UrmaFeId8 for level 2 uboe
	UrmaFeId8 = 8
	// UrmaFeId9 for level 2 uboe
	UrmaFeId9 = 9
	// FeIdIndexBit bit position in byte start
	FeIdIndexBit = 5
	// FeIdIndexByte byte position in eid byte array start with 1
	FeIdIndexByte = 8
	// FeIdMask fe id value mask
	FeIdMask = 0x1F
	// InvalidSuperPodID all f -> super pod / not super pod
	InvalidSuperPodID = 0xffffffff
	// InvalidSuperPodSize all f -> super pod / not super pod
	InvalidSuperPodSize = 0xffffffff
	// A5ServerLevel2UboePort defines the fixed uplink port used for Server Level‑2 UBoE topology.
	A5ServerLevel2UboePort = "1/8"
)

const (
	// PortIDSuffixLen the suffix length of portId
	PortIDSuffixLen = 2
	// DieIDOffset dieId's offset
	DieIDOffset = 3
	// PortIdLimit is the portId limit
	PortIdLimit = 8
	// PortId0 is the first portId
	PortId0 = 0
	// DieID0 die id 0
	DieID0 = 0
	//DieID1 die id 1
	DieID1 = 1
)

var (
	// Ascend960PodDie0PgPorts defines the die 0 PG members for Ascend960 PoD levels 0 and 1.
	Ascend960PodDie0PgPorts = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	// Ascend960PodDie1PgPorts defines the die 1 PG members for Ascend960 PoD levels 0 and 1.
	Ascend960PodDie1PgPorts = []int{4, 5, 6, 7, 8, 9, 10, 11}
	// Ascend960ServerDie0PgPorts defines the die 0 PG members for Ascend960 Server levels 0 and 1.
	Ascend960ServerDie0PgPorts = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19}
	// Ascend960ServerDie1PgPorts defines the die 1 PG members for Ascend960 Server levels 0 and 1.
	Ascend960ServerDie1PgPorts = []int{8, 9, 10, 11, 12, 13, 14, 15}
	// Ascend960UbgPorts lists the die 1 UBG ports for Ascend960 level 2.
	Ascend960UbgPorts = []int{16, 17, 18, 19}
	// Ascend960ServerUboePorts lists the die 1 UBoE ports for Ascend960 Server level 2.
	Ascend960ServerUboePorts = []int{18, 19}
)

// IsPodSuperPodType reports whether the given super pod type is a POD form for the Ascend950/960 generations.
func IsPodSuperPodType(superPodType int32) bool {
	return superPodType == ProductType1D ||
		superPodType == ProductType960Pod ||
		superPodType == ProductType960PodTurbo ||
		superPodType == ProductType960PodKVU
}

// IsServerSuperPodType reports whether the given super pod type is a server form for the Ascend950/960 generations.
func IsServerSuperPodType(superPodType int32) bool {
	return superPodType == ProductType16PServer ||
		superPodType == ProductType960Server5809s
}
