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

set -euo pipefail
umask 022
dependencies="$PWD/.nightly/dependencies"
mkdir -p /workspace
cd /workspace
# 旧构建脚本依赖 /workspace 布局，要求每个 job 使用独立容器。
python3 - <<'PY'
import json, os, shlex
context = json.loads(os.environ["CONTEXT"])
with open("nightly-context.env", "w") as output:
    for key in ("source_repo", "source_ref", "version", "run_id", "obs_prefix"):
        output.write("export " + key.upper() + "=" + shlex.quote(context[key]) + "\n")
PY
source nightly-context.env
case "$SERVICE" in
  ascend-faultdiag|ascend-clusterops-agent)
    # Follow AgentSDK: use the image's python3 from PATH.
    python3 --version
    python3 - <<'PY'
import os, shlex, sys
if sys.version_info < (3, 9):
    sys.exit("Python >= 3.9 is required for this component's build dependencies")
with open("nightly-context.env", "a") as output:
    output.write("export CI_BUILD_PYTHON_HOME=" + shlex.quote(os.path.dirname(sys.executable)) + "\n")
    output.write("export PY=" + shlex.quote(sys.executable) + "\n")
PY
    source nightly-context.env
    ;;
esac
export GIT_TERMINAL_PROMPT=0
git clone --depth 1 -b "$SOURCE_REF" -- "$SOURCE_REPO" mind-cluster
# 使用已下载的 CI 配置，避免运行时依赖私有 CI 仓库。
python3 - <<'PY'
import pathlib
config = """mindxdlversion=26.3.0
Volcano:v26.3.0
docker_runtime:26.3.0
HCCL-Controller:v26.3.0
Ascend Device Plugin:v26.3.0
npu-exporter:v26.3.0
ascend_npu_burn:26.3.0
"""
pathlib.Path("/workspace/mind-cluster/.gitcode/workflows/config/service_config.ini").write_text(config)
PY

export WORKSPACE=/workspace GOPATH=/workspace
component="/workspace/mind-cluster/component/$SERVICE"
case "$SERVICE" in
  ascend-docker-runtime)
    git clone --depth=1 -b v1.1.10 https://gitee.com/openeuler/libboundscheck.git "$component/platform/libboundscheck"
    git clone --depth=1 -b openEuler-22.03-LTS https://gitee.com/src-openeuler/makeself.git "$component/opensource/makeself"
    tar -xzf "$component/opensource/makeself/makeself-2.4.2.tar.gz" -C "$component/opensource"
    ;;
  mindio)
    python3 -m pip install wheel --upgrade setuptools
    git clone --depth=1 -b master https://gitee.com/openeuler/libboundscheck.git /workspace/3rdparty/libboundscheck/libboundscheck
    git clone --depth=1 -b master https://gitee.com/openeuler/ubs-comm.git /workspace/3rdparty/ubs-comm/ubs-comm
    for target in acp tft; do
      mkdir -p "$component/$target/3rdparty/libboundscheck" "$component/$target/3rdparty/spdlog"
      cp -R /workspace/3rdparty/libboundscheck/libboundscheck "$component/$target/3rdparty/libboundscheck/"
      unzip -q "$dependencies/spdlog-1.12.0.zip" -d "$component/$target/3rdparty/spdlog/"
      mv "$component/$target/3rdparty/spdlog/spdlog-1.12.0" "$component/$target/3rdparty/spdlog/spdlog"
    done
    mkdir -p "$component/acp/3rdparty/ubs-comm"
    cp -R /workspace/3rdparty/ubs-comm/ubs-comm "$component/acp/3rdparty/ubs-comm/"
    ;;
  ascend-faultdiag)
    "$PY" -m pip install wheel setuptools numpy==1.26.4 joblib pandas scikit-learn ply
    ;;
  ascend-clusterops-agent)
    "$PY" -m pip install wheel 'setuptools>=61'
    ;;
  ascend-for-volcano)
    ;;
  helm-deploy-tool)
    curl --fail --silent --show-error https://get.helm.sh/helm-v3.17.3-linux-arm64.tar.gz -o /workspace/helm.tar.gz
    tar -xzf /workspace/helm.tar.gz -C /workspace
    install /workspace/linux-arm64/helm /usr/local/bin/helm
    install "$dependencies/yq_linux_arm64" /usr/local/bin/yq
    ;;
  *)
    python3 -m pip install wheel --upgrade setuptools
    ;;
esac
