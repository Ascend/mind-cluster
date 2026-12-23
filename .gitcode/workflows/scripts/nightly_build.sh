#!/bin/bash
set -euo pipefail
source /workspace/nightly-context.env
export WORKSPACE=/workspace GOPATH=/workspace
set +u
source /opt/openEuler/gcc-toolset-7/enable
set -u
scripts=/workspace/mind-cluster/.gitcode/workflows/build
component="/workspace/mind-cluster/component/$SERVICE"
dos2unix "$scripts"/*.sh
compile() {
  (cd "$scripts" && bash ci_build.sh mind-cluster "$SOURCE_REF" "$SERVICE" "$@")
}
case "$SERVICE" in
  ascend-for-volcano)
    mkdir -p /workspace/src/volcano.sh "$component/output"
    for base in 1.9 1.12 1.15; do
      cp -R "/opt/buildtools/volcano_opensource/volcano_$base/volcano" /workspace/src/volcano.sh/volcano
      cp -R "$component" /workspace/src/volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin
      rm -rf /workspace/src/volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/output
      # Restore build templates without copying artifacts from earlier Volcano versions.
      mkdir -p /workspace/src/volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/output
      cp -R "$component/output/alpine" "$component/output/openeuler" /workspace/src/volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/output/
      compile "v$base.0"
      built=/workspace/src/volcano.sh/volcano/pkg/scheduler/plugins/ascend-volcano-plugin/output
      mkdir -p "$component/output/volcano-v$base.0"
      cp -R "$built/." "$component/output/volcano-v$base.0/"
      rm -rf /workspace/src/volcano.sh/volcano
    done
    ;;
  mindio)
    compile acp
    compile tft
    mkdir -p "$component/output"
    for target in acp tft; do
      cp "$component/$target/output/"*.whl "$component/output/"
    done
    ;;
  ascend-faultdiag)
    export CC="$(command -v gcc)" CXX="$(command -v g++)"
    compile
    ;;
  ascend-clusterops-agent)
    compile
    ;;
  *)
    compile
    ;;
esac
(cd "$scripts" && bash build_package.sh "$SERVICE" "$SOURCE_REF" "$RUN_ID" nightly)

output="$component/output"
if [ "$SERVICE" = helm-deploy-tool ]; then
  output=/workspace/mind-cluster/helm-deploy-tool/output
fi
mkdir -p .nightly/upload
shopt -s nullglob
cp "$output"/Ascend*.{zip,run,sha256sum,json} .nightly/upload/
mkdir -p .nightly/artifacts
(cd .nightly/upload && zip -r "../artifacts/artifacts_${SERVICE}_${ARCH}.zip" .)
printf 'object_prefix=%s/\n' "$OBS_PREFIX" >> "$ATOMGIT_OUTPUT"
