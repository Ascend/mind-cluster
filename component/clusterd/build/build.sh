#!/bin/bash

# Perform build clusterd
# Copyright @ Huawei Technologies CO., Ltd. 2024-2024. All rights reserved
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
# http://www.apache.org/licenses/LICENSE-2.0
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
# ============================================================================

set -e
CUR_DIR=$(dirname $(readlink -f $0))
TOP_DIR=$(realpath "${CUR_DIR}"/..)
export GO111MODULE="on"
export GOTOOLCHAIN="go1.21.13"
VER_FILE="${TOP_DIR}"/service_config.ini
build_version="v26.2.0"
output_name="clusterd"
if [ -f "$VER_FILE" ]; then
  line=$(sed -n '1p' "$VER_FILE" 2>&1)
  #cut the chars after ':' and add char 'v', the final example is v3.0.0
  build_version="v"${line#*=}
fi

GIT_COMMIT=$(git rev-parse --verify HEAD 2>/dev/null || echo "unknown")
GIT_BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "unknown")
GO_VERSION=$(go version | awk '{print $3}')

arch=$(arch 2>&1)
echo "Build Architecture is" "${arch}"
os_type=$(arch)

docker_zip_name="Ascend-mindxdl-clusterd_${build_version:1}_linux-${arch}.zip"

function clean() {
  rm -rf "${TOP_DIR}"/output
  mkdir -p "${TOP_DIR}"/output
}

function build() {
  cd "${TOP_DIR}"
  go mod tidy
  export CGO_ENABLED=0
  export CGO_CFLAGS="-fstack-protector-strong -D_FORTIFY_SOURCE=2 -O2 -fPIC -ftrapv"
  export CGO_CPPFLAGS="-fstack-protector-strong -D_FORTIFY_SOURCE=2 -O2 -fPIC -ftrapv"
  go build -mod=mod -buildmode=pie -ldflags "-X main.BuildName=${output_name} \
              -X main.BuildScene=${build_scene} \
              -X main.BuildVersion=${build_version}_linux-${os_type} \
              -X ascend-common/common-utils/version.Version=${build_version} \
              -X ascend-common/common-utils/version.GitCommit=${GIT_COMMIT} \
              -X ascend-common/common-utils/version.GitBranch=${GIT_BRANCH} \
              -X ascend-common/common-utils/version.BuildOS=linux \
              -X ascend-common/common-utils/version.BuildArch=${arch} \
              -X ascend-common/common-utils/version.GoVersion=${GO_VERSION} \
              -buildid none \
              -s \
              -linkmode=external \
              -extldflags=-Wl,-z,relro,-z,now,-z,noexecstack" \
              -o "${output_name}"  \
              -trimpath
  ls "${output_name}"
  if [ $? -ne 0 ]; then
      echo "fail to find clusterd"
      exit 1
  fi
}

function mv_file() {
  mv "${TOP_DIR}/${output_name}" "${TOP_DIR}"/output
  cd "${TOP_DIR}"
  sed -i "s/clusterd:.*/clusterd:${build_version}/" "$CUR_DIR"/clusterd.yaml
  sed -i "s/ClusterD Version .*/ClusterD Version ${build_version}/" "$CUR_DIR"/agreement.txt
  cp "$CUR_DIR"/Dockerfile "$TOP_DIR"/output/
  cp "$CUR_DIR"/Dockerfile.openeuler "$TOP_DIR"/output/
  cp "$CUR_DIR"/faultDuration.json "$TOP_DIR"/output/
  cp "$CUR_DIR"/relationFaultCustomization.json "$TOP_DIR"/output/
  cp "$CUR_DIR"/publicFaultConfiguration.json "$TOP_DIR"/output/
  cp "$CUR_DIR"/clusterd.yaml "$TOP_DIR"/output/clusterd-"${build_version}".yaml
  cp "$CUR_DIR"/fdConfig.yaml "$TOP_DIR"/output/
  cp "$CUR_DIR"/agreement.txt "$TOP_DIR"/output/
  cp -r "$TOP_DIR"/pkg/application/rackopt/migration-analysis "$TOP_DIR"/output/
  sed -i "s#output/clusterd#clusterd#" "$TOP_DIR"/output/Dockerfile
  sed -i "s#output/clusterd#clusterd#" "$TOP_DIR"/output/Dockerfile.openeuler
  change_mod
}

function change_mod() {
  chmod 400 "$TOP_DIR"/output/*
  chmod 500 "${TOP_DIR}/output/${output_name}"
  chmod 500 "$TOP_DIR"/output/migration-analysis
  chmod -R a=,u+rX "$TOP_DIR"/output/migration-analysis
}

function main() {
  clean
  build
  mv_file
}

main
