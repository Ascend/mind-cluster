set -ex

cd ${ATOMGIT_WORKSPACE}
ls -al ./

unzip -o "artifacts_x86_64.zip"
unzip -o "artifacts_aarch64.zip"

# Reuse the executor's daily smoke packages when this PR's artifacts carry no
# component packages (e.g. deploy-script-only changes produce placeholders).
# The daily smoke set is refreshed from OBS every 06:00 by daily_deploy.sh into
# /home/update/ (version follows /home/update/version_line, currently 26.3.0),
# so it must NOT point at PR build leftovers
# such as /workspace/dlPackage/aarch64 which PR jobs overwrite.
# Packages are chosen from change.txt by file name, not directory layout, so the
# deploy scripts can move without breaking the mapping:
#   - deploy_<component>.py / install_<component>.py selects that component only
#     (underscores -> dashes)
#   - version_compatibility.py selects volcano (volcano-only version table)
#   - generic deploy framework (deploy_component.py / base_deployer.py /
#     device_plugin_tools.py / cluster_client.py) selects the full set
#   - shared deploy modules used by every component's deploy flow
#     (set_env.py / kubernetes_tools.py / ssh_client.py / node_client.py /
#     command_tools.py / job_tools.py / training_tools.py) select the full set
#   - any other presmoke file that maps to no specific component (e.g. a newly
#     added shared module) falls back to the full set, so its change is really
#     exercised instead of silently skipped
# PreSmoke then really deploys the affected component(s) and checks the rest
# against existing cluster pods. If a selected component's package is missing
# from the cache, PreSmoke aborts instead of silently skipping that component
# and risking a false pass.
if ! ls Ascend-mindxdl-*.zip >/dev/null 2>&1; then
    echo "[presmoke] no component packages in artifacts; reusing /home/update daily smoke cache"
    CACHE_ROOT=/home/update
    missing_pkgs=""
    cp_cache() {
        local src
        src=$(find "${CACHE_ROOT}" -maxdepth 2 -name "Ascend-mindxdl-${1}_*_linux-aarch64.zip" 2>/dev/null | head -1)
        if [ -n "${src}" ]; then
            cp -f "${src}" ./
        else
            missing_pkgs="${missing_pkgs} ${1}"
        fi
    }
    changed_list=$(tr -d '\r' < change.txt)
    full_set=0
    # Generic deploy framework (basename match) -> full set.
    if grep -qE '(^|/)(deploy_component|base_deployer|device_plugin_tools|cluster_client)\.py$' <<< "${changed_list}"; then
        echo "[presmoke] generic deploy framework changed; reusing full component set"
        full_set=1
    fi
    # Shared deploy modules used by every component's deploy flow. They name no
    # specific component, so their changes must be verified by deploying the
    # full set; otherwise they would silently no-op against existing pods.
    if [ "${full_set}" -eq 0 ] && grep -qE '(^|/)(set_env|kubernetes_tools|ssh_client|node_client|command_tools|job_tools|training_tools)\.py$' <<< "${changed_list}"; then
        echo "[presmoke] shared deploy module changed; reusing full component set"
        full_set=1
    fi
    if [ "${full_set}" -eq 1 ]; then
        for c in volcano ascend-operator clusterd noded npu-exporter device-plugin; do
            cp_cache "${c}"
        done
    else
        matched=0
        # deploy_<component>.py / install_<component>.py (basename match) -> that component only.
        while read -r changed; do
            base=$(basename "${changed}" .py)
            name=${base#deploy_}   # deploy_ascend_operator -> ascend_operator
            name=${name#install_}  # install_ascend_operator -> ascend_operator
            if [ "${name}" = "manager" ]; then  # install_manager.py is the entry, handled above
                continue
            fi
            cp_cache "${name//_/-}"             # ascend-operator
            matched=1
        done < <(grep -E '(^|/)(deploy|install)_[A-Za-z0-9_]+\.py$' <<< "${changed_list}" | sort -u)
        # version_compatibility.py (volcano version table) affects volcano only.
        if grep -qE '(^|/)version_compatibility\.py$' <<< "${changed_list}"; then
            cp_cache volcano
            matched=1
        fi
        # Fallback: any other presmoke deploy-framework file that maps to no
        # specific component (e.g. a newly added shared module) -> full set, so
        # the change is really exercised instead of silently skipped.
        if [ "${matched}" -eq 0 ] && grep -qE '(^|/)presmoke/' <<< "${changed_list}"; then
            echo "[presmoke] presmoke file changed without a specific component; reusing full component set"
            for c in volcano ascend-operator clusterd noded npu-exporter device-plugin; do
                cp_cache "${c}"
            done
        fi
    fi
    if [ -n "${missing_pkgs}" ]; then
        echo "[presmoke] ERROR: selected component package(s) missing from cache:${missing_pkgs}" >&2
        echo "[presmoke] refresh /home/update daily smoke cache or build the component; abort to avoid a false pass" >&2
        exit 1
    fi
    if ! ls Ascend-mindxdl-*.zip >/dev/null 2>&1; then
        echo "[presmoke] warning: no cached packages reused; PreSmoke will rely on existing cluster pods"
    fi
fi

export BASE_DIR=${ATOMGIT_WORKSPACE}/mind-cluster/presmoke/cases/testcases/
cp -rf /workspace/ST/test.sh ./
ls -al "${ATOMGIT_WORKSPACE}"
sh test.sh ${ATOMGIT_WORKSPACE}
