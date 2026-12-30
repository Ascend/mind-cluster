#!/bin/bash
# Perform build ascend-dynamic-resource-allocation
# Copyright 2026. Huawei Technologies Co.,Ltd. All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#    http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ==============================================================================
set -e

CUR_DIR=$(dirname "$(readlink -f "$0")")
TOP_DIR=$(realpath "${CUR_DIR}"/..)

build_version="v26.3.0"
version_file="${TOP_DIR}"/service_config.ini
if  [ -f "$version_file" ]; then
  line=$(sed -n '1p' "$version_file" 2>&1)
  #cut the chars after ':' and add char 'v', the final example is v3.0.0
  build_version="v"${line#*=}
fi

GIT_COMMIT=$(git rev-parse --verify HEAD 2>/dev/null || echo "unknown")
GIT_BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")
GO_VERSION=$(go version | awk '{print $3}')
os_type=$(arch)

npu_name="npu-kubelet-plugin"
dpu_name="dpu-kubelet-plugin"
build_type=build

if [ "$1" == "ci" ] || [ "$2" == "ci" ]; then
    export GO111MODULE="on"
    export GONOSUMDB="*"
    build_type=ci
fi

if [ "$1" == "edge" ]; then
   build_scene="edge"
fi

function clean() {
    rm -rf "${TOP_DIR}"/output
    mkdir -p "${TOP_DIR}"/output
}

function build_plugin() {
    cd "${TOP_DIR}"
    export CGO_ENABLED=1
    export CGO_CFLAGS="-fstack-protector-strong -D_FORTIFY_SOURCE=2 -O2 -fPIC -ftrapv"
    export CGO_CPPFLAGS="-fstack-protector-strong -D_FORTIFY_SOURCE=2 -O2 -fPIC -ftrapv"
    local version_ldflags="-X ascend-common/common-utils/version.Version=${build_version} \
        -X ascend-common/common-utils/version.GitCommit=${GIT_COMMIT} \
        -X ascend-common/common-utils/version.GitBranch=${GIT_BRANCH} \
        -X ascend-common/common-utils/version.BuildOS=linux \
        -X ascend-common/common-utils/version.BuildArch=${os_type} \
        -X ascend-common/common-utils/version.GoVersion=${GO_VERSION}"
    local build_ldflags="-bindnow -buildid none -s ${version_ldflags}"
    go build -mod=mod -buildmode=pie -v -ldflags "${build_ldflags}" \
        -o "${npu_name}" "${TOP_DIR}"
    go build -mod=mod -buildmode=pie -v -ldflags "${build_ldflags}" \
        -o "${dpu_name}" ./cmd/dpu-kubelet-plugin
}

function mv_file() {
    mv "${TOP_DIR}/${npu_name}"   "${TOP_DIR}"/output
    mv "${TOP_DIR}/${dpu_name}"   "${TOP_DIR}"/output
    cp "${TOP_DIR}/build/Dockerfile"   "${TOP_DIR}"/output
    cp "${TOP_DIR}/build/Dockerfile.openeuler"   "${TOP_DIR}"/output
    cp "${TOP_DIR}/build/ascend-dra-driver.yaml"   "${TOP_DIR}"/output/ascend-dra-driver-"${build_version}".yaml
    sed -i "s/ascend-dra:.*/ascend-dra:${build_version}/" "${TOP_DIR}"/output/ascend-dra-driver-"${build_version}".yaml
    cp "${TOP_DIR}/build/agreement.txt"   "${TOP_DIR}"/output
    sed -i "s/Ascend Dynamic Resource Allocation Version .*/Ascend Dynamic Resource Allocation Version ${build_version}/" \
        "${TOP_DIR}"/output/agreement.txt
    # the fault code table ships with the image (the DP layout: /usr/local/faultCode.json);
    # the single source of truth stays with the faultdetection library
    cp "${TOP_DIR}/../ascend-common/faultdetection/npu/config/data/faultCode.json"   "${TOP_DIR}"/output
}

function change_mod() {
    chmod 400 "$TOP_DIR"/output/*
    chmod 500 "${TOP_DIR}/output/${npu_name}" "${TOP_DIR}/output/${dpu_name}"
}

function main() {
  clean
  build_plugin
  mv_file
  change_mod
}

main $1
