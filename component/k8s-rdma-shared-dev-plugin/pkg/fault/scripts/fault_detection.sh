#!/bin/bash
# Copyright 2026 Huawei Technologies Co., Ltd.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
# http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

function get_eth_name_by_hca_name() {
	hca=$1
	# 读取端口1的GID表项0关联的网卡名。eth挂载到pod后，hca的device/net目录会消失，但GID表项关联的网卡名保持不变
	eth_name=$(cat /sys/class/infiniband/${hca}/ports/1/gid_attrs/ndevs/0 2>/dev/null || echo "")
	echo $eth_name
}

function get_hic_name() {
	hca=$1
	eth_name=$(get_eth_name_by_hca_name $hca)
	if [[ -z "$eth_name" ]]; then
		echo ""
		return
	fi
	hinicadm5 info 2>/dev/null | grep -B8 $eth_name | grep "|----.*CAL_" | tail -n 1 |grep -oP "(?<=\-\-\-\-)(.*)(?=\()" || echo ""
}

# 用于检测DPU的UB端口是否断开，任一端口断开即成立
function check_ub_port() {
	hca=$1

	hic_name=$(get_hic_name $hca)
	if [[ -z "$hic_name" ]]; then
		echo "false:cannot get hic name for hca $hca"
		return
	fi

	output=$(hinicadm5 host_topo -i $hic_name -a | grep link)
	if [[ -z "$output" ]]; then
		echo "false:failed to get host_topo info for $hic_name"
		return
	fi

	result="false"
	port_list=""
	down_count=0
	index=0

	while read -r line; do
		link_status=$(echo "$line" | grep -oP 'width:\(cap \K0x[0-9]+(?=,cur)|cur \K0x[0-9]+')
		arr=($link_status)
		cur=${arr[1]}

		if [[ "$cur" == "0x0" ]]; then
			down_count=$((down_count + 1))
			port_list="$port_list port $index"
		fi
		index=$((index+1))
	done <<< "$output"

	if [[ $down_count -gt 0 ]]; then
		result="true"
	fi

	if [[ "$result" == "true" ]]; then
		echo "true:ub port down on$port_list, count: $down_count for hca $hca"
	else
		echo "false:all ub ports normal for hca $hca"
	fi
}

# 用于检测DPU的UB端口是否出现降lane，任意端口出现降lane则成立
function check_ub_lane() {
	hca=$1
	hic_name=$(get_hic_name $hca)
	if [[ -z "$hic_name" ]]; then
		echo "false:cannot get hic name for hca $hca"
		return
	fi

	#hinicadm5 host_topo -i hinic0 -a | grep link 命令输出如下
	# link: width:(cap 0x4,cur 0x4) Speed:(cap 0x7,cur 0x7)
	# link: width:(cap 0x4,cur 0x4) Speed:(cap 0x7,cur 0x7)
	# link: width:(cap 0x4,cur 0x4) Speed:(cap 0x7,cur 0x7)
	# ...
	# 输出行数与端口数量相同, 其中cur表示当前lane数，cap表示链路能力
	# 当cur与cap不同时表示出现降lane
	# 当cur为0时表示断链，不属于降lane（由check_ub_port上报）
	output=$(hinicadm5 host_topo -i $hic_name -a | grep link)
	if [[ -z "$output" ]]; then
		echo "false:failed to get host_topo info for $hic_name"
		return
	fi

	port_list=""
	down_count=0
	index=0

	while read -r line; do
		link_status=$(echo "$line" | grep -oP 'width:\(cap \K0x[0-9]+(?=,cur)|cur \K0x[0-9]+')
		arr=($link_status)
		cap=${arr[0]}
		cur=${arr[1]}
		if [[ "$cur" != "0x0" && "$cap" != "$cur" ]]; then
			down_count=$((down_count + 1))
			port_list="$port_list port $index"
		fi
		index=$((index+1))
	done <<< "$output"

	if [[ $down_count -gt 0 ]]; then
		echo "true:lane down detected on$port_list for hca $hca"
	else
		echo "false:all lanes normal for hca $hca"
	fi
}

# 最大探测卡槽数：当前支持 8 个槽位（hinic0~hinic7）。
# card_num 是当前存活卡数量，掉卡后卡号可能不连续，不能用作遍历上界。
MAX_CARD_PROBE=8

function check_dpu_card_drop() {
	hca=$1

	if ! command -v hinicadm5 &>/dev/null; then
		echo "false:hinicadm5 not found, cannot check card drop for hca $hca"
		return
	fi
	card_num=$(hinicadm5 info 2>/dev/null | grep -oP "Card num[^0-9]*\K[0-9]+")
	if [[ -z "$card_num" ]]; then
		echo "false:failed to get card num"
		return
	fi
	if [[ "$card_num" -eq 0 ]]; then
		echo "false:get card num = 0, skip"
		return
	fi

	for((i=0;i<MAX_CARD_PROBE;i++))
	do
		cfg_template_index=$(hinicadm5 cfg_template -i hinic$i 2>/dev/null | grep "Current" | grep -oP "Cfg template index[^0-9]*\K[0-9]+")
		# 配置模板为如下格式：
		# "Template[ 1]: ETH_2X400GR4_4DAVID_2HOST"
		cfg_template=$(hinicadm5 cfg_template -i hinic$i 2>/dev/null | grep -oP "Template\[ ${cfg_template_index}\]: \K\S+")
		if [[ ! -z "$cfg_template" ]]; then
			break
		fi
	done
	if [[ -z "$cfg_template" ]]; then
		echo "false:failed to get cfg template"
		return
	fi
	# 配置模板说明
	# ETH_2X400GR4_UBC_4DAVID_2HOST   物理口为2个400G，每个DPU对应4个NPU
	# ETH_2X400GR4_UBC_2DAVID_1HOST   物理口为2个400G，每个DPU对应2个NPU
	# ETH_4X200GR2_UBC_4DAVID_2HOST   物理口为4个200G，每个DPU对应4个NPU
	# ETH_4X200GR2_UBC_2DAVID_1HOST   物理口为4个200G，每个DPU对应2个NPU
	# 服务器两类配置模板,主要区别在物理口速率，DPU数量不变
	# ETH_2X400GR4_UBC_2HOST_UB_EXP
	# ETH_4X200GR4_UBC_2HOST_UB_EXP
	case $cfg_template in
		ETH_2X400GR4_UBC_4DAVID_2HOST|ETH_4X200GR2_UBC_4DAVID_2HOST)
			expected_phy_num=2
			;;
		ETH_2X400GR4_UBC_2DAVID_1HOST|ETH_4X200GR2_UBC_2DAVID_1HOST)
			expected_phy_num=4
			;;
		ETH_2X400GR4_UBC_2HOST_UB_EXP|ETH_4X200GR4_UBC_2HOST_UB_EXP) # server
			expected_phy_num=4
			;;
		*) # 其他不支持机型设置为0，不检查
			expected_phy_num=0
			;;
	esac
	if [[ "$expected_phy_num" -eq 0 ]]; then
		echo "false:no card drop detected, expected_phy_num=0"
		return
	fi
	if [[ "$card_num" -ge "$expected_phy_num" ]]; then
		echo "false:no card drop detected, card num=$card_num"
	else
		echo "true:card drop detected, expected=$expected_phy_num, actual=$card_num"
	fi
}

"$@"
