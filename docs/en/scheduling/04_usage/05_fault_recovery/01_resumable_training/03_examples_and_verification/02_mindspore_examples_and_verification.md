# MindSpore Scenario Example

This chapter provides an end-to-end example of resumable training in the MindSpore scenario.

>[!NOTE]
>
>- This chapter uses DeepSeek-V4-Flash model training on an Atlas 950 SuperPoD (Liquid-Cooled) as an example to describe how to use **job-level rescheduling** and **pod-level rescheduling** in the MindSpore **dynamic graph (PyNative)** scenario.
>- The model, dataset, and parallel configuration in the example are used only to demonstrate the procedure. Replace them according to your actual service.
>- To use Atlas A2 products/Atlas A3 products and the MindSpore **static graph** capability, use the 26.2.0 version of [MindSpore Scenario Example](https://gitcode.com/Ascend/mind-cluster/blob/release_v26.2.0/docs/en/scheduling/04_usage/05_fault_recovery/01_resumable_training/03_examples_and_verification/02_mindspore_examples_and_verification.md) and its matching versions. This chapter no longer provides that content.

## Creating an Image<a name="ZH-CN_TOPIC_0000002511426469-mindspore"></a>

The [MindSpore Transformers suite](https://gitcode.com/mindspore/mindformers) (hereinafter referred to as MindFormers) aims to build a full-process development suite for large model training, fine-tuning, evaluation, inference, and deployment. It provides mainstream Transformer pre-trained models and SOTA downstream applications, and covers rich parallel features. It is intended to help users easily implement large model training and innovative R&D.

The quick start of the [MindSpore Transformers documentation](https://www.mindspore.cn/mindformers/docs/en/r2.1.0/installation.html) includes installation and quick start chapters, which can be referenced when creating the image.

This chapter creates a training image based on the openEuler 24.03 LTS base OS.

### Preparing Software Packages<a name="section_mindspore_a5_packages"></a>

Obtain the software packages for the corresponding OS as shown in Table 1, and prepare the Dockerfile and script files required for image building. In the software package names, {version} indicates the version, and {arch} indicates the architecture.

**Table 1** Preparing software packages

<a name="zh-cn_topic_mindspore_a5_pkg_table"></a>
<table><thead align="left"><tr id="zh-cn_topic_mindspore_a5_pkg_row_head">
<th class="cellrowborder" valign="top" width="24.55%" id="mcps1.2.5.1.1"><p id="zh-cn_topic_mindspore_a5_pkg_ph1"><a name="zh-cn_topic_mindspore_a5_pkg_ph1"></a>Software Package</p>
</th>
<th class="cellrowborder" valign="top" width="25.45%" id="mcps1.2.5.1.2"><p id="zh-cn_topic_mindspore_a5_pkg_ph2"><a name="zh-cn_topic_mindspore_a5_pkg_ph2"></a>Mandatory</p>
</th>
<th class="cellrowborder" valign="top" width="24.55%" id="mcps1.2.5.1.3"><p id="zh-cn_topic_mindspore_a5_pkg_ph3"><a name="zh-cn_topic_mindspore_a5_pkg_ph3"></a>Description</p>
</th>
<th class="cellrowborder" valign="top" width="25.45%" id="mcps1.2.5.1.4"><p id="zh-cn_topic_mindspore_a5_pkg_ph4"><a name="zh-cn_topic_mindspore_a5_pkg_ph4"></a>Obtaining Method</p>
</th>
</tr>
</thead>
<tbody>
<tr id="zh-cn_topic_mindspore_a5_pkg_row1">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r1c1"><a name="zh-cn_topic_mindspore_a5_pkg_r1c1"></a>openEuler 24.03 LTS base image</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r1c2"><a name="zh-cn_topic_mindspore_a5_pkg_r1c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r1c3"><a name="zh-cn_topic_mindspore_a5_pkg_r1c3"></a>Base OS image of the training image.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r1c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r1c4p1"></a>docker pull openeuler/openeuler:24.03-lts</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row2">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r2c1"><a name="zh-cn_topic_mindspore_a5_pkg_r2c1"></a>Python-3.12.4.tgz</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r2c2"><a name="zh-cn_topic_mindspore_a5_pkg_r2c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r2c3"><a name="zh-cn_topic_mindspore_a5_pkg_r2c3"></a>Python source package, used to compile and install the Python interpreter.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r2c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r2c4p1"></a>wget https://www.python.org/ftp/python/3.12.4/Python-3.12.4.tgz</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row3">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r3c1"><a name="zh-cn_topic_mindspore_a5_pkg_r3c1"></a>umdk-urma-{version}.{arch}.rpm.tar.gz</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r3c2"><a name="zh-cn_topic_mindspore_a5_pkg_r3c2"></a>No</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r3c3"><a name="zh-cn_topic_mindspore_a5_pkg_r3c3"></a>UMDK (user-mode files of the UB driver). Not required when Ascend Docker Runtime is used: the runtime mounts the UMDK/UB user-mode driver files of the host into the training container. Install it only when the image must contain UMDK, and its version must be the same as that on the host.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r3c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r3c4p1"></a>Download from the archive directory of the <a href="https://mirrors.huaweicloud.com/ascend/" target="_blank" rel="noopener noreferrer">Huawei Cloud mirror repository</a>.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row4">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r4c1"><a name="zh-cn_topic_mindspore_a5_pkg_r4c1"></a>Ascend-cann-toolkit_{version}_linux-{arch}.run</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r4c2"><a name="zh-cn_topic_mindspore_a5_pkg_r4c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r4c3"><a name="zh-cn_topic_mindspore_a5_pkg_r4c3"></a>CANN Toolkit development suite package.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r4c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r4c4p1"></a>Click this<a href="https://www.hiascend.com/en-sg/cann/download?versionId=817&ids=d806%2Ch0501%2Ch0601%2Ch0703" target="_blank" rel="noopener noreferrer"> download link</a> to obtain the package that matches the server model.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row5">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r5c1"><a name="zh-cn_topic_mindspore_a5_pkg_r5c1"></a>Ascend-cann-950-ops_{version}_linux-{arch}.run</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r5c2"><a name="zh-cn_topic_mindspore_a5_pkg_r5c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r5c3"><a name="zh-cn_topic_mindspore_a5_pkg_r5c3"></a>CANN operator package.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r5c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r5c4p1"></a>Click this <a href="https://www.hiascend.com/en-sg/cann/download?versionId=817&ids=d806%2Ch0501%2Ch0601%2Ch0703" target="_blank" rel="noopener noreferrer">download link</a> to obtain the package that matches the server model.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row6">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r6c1"><a name="zh-cn_topic_mindspore_a5_pkg_r6c1"></a>version.info</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r6c2"><a name="zh-cn_topic_mindspore_a5_pkg_r6c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r6c3"><a name="zh-cn_topic_mindspore_a5_pkg_r6c3"></a>Driver version information file.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r6c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r6c4p1"></a>Copy the "/usr/local/Ascend/driver/version.info" file from the host.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row7">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r7c1"><a name="zh-cn_topic_mindspore_a5_pkg_r7c1"></a>ascend_install.info</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r7c2"><a name="zh-cn_topic_mindspore_a5_pkg_r7c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r7c3"><a name="zh-cn_topic_mindspore_a5_pkg_r7c3"></a>Driver installation information file.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r7c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r7c4p1"></a>Copy the "/etc/ascend_install.info" file from the host.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row8">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r8c1"><a name="zh-cn_topic_mindspore_a5_pkg_r8c1"></a>MindFormers repository</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r8c2"><a name="zh-cn_topic_mindspore_a5_pkg_r8c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r8c3"><a name="zh-cn_topic_mindspore_a5_pkg_r8c3"></a>A full-process development suite for large model training, fine-tuning, evaluation, inference, and deployment. It provides mainstream Transformer pre-trained models and SOTA downstream applications, and covers rich parallel features.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r8c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r8c4p1"></a>git clone -b r2.1.0 https://gitcode.com/mindspore/mindformers.git</p>
<p id="zh-cn_topic_mindspore_a5_pkg_r8c4p2"><a name="zh-cn_topic_mindspore_a5_pkg_r8c4p2"></a>commit 63ee1d5bed3d46289f0cf50cfce7e7e778cd89c9</p>
<p id="zh-cn_topic_mindspore_a5_pkg_r8c4p3"><a name="zh-cn_topic_mindspore_a5_pkg_r8c4p3"></a>Compiled and installed from source in the image.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row9">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r9c1"><a name="zh-cn_topic_mindspore_a5_pkg_r9c1"></a>HyperParallel repository</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r9c2"><a name="zh-cn_topic_mindspore_a5_pkg_r9c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r9c3"><a name="zh-cn_topic_mindspore_a5_pkg_r9c3"></a>A distributed parallel acceleration library that is affinity to Ascend SuperPoDs.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r9c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r9c4p1"></a>git clone -b r1.0.0 https://gitcode.com/mindspore/hyper-parallel.git</p>
<p id="zh-cn_topic_mindspore_a5_pkg_r9c4p2"><a name="zh-cn_topic_mindspore_a5_pkg_r9c4p2"></a>commit c95c7514053abdd9460b6b55cf4b4021ffbc246d</p>
<p id="zh-cn_topic_mindspore_a5_pkg_r9c4p3"><a name="zh-cn_topic_mindspore_a5_pkg_r9c4p3"></a>Compiled and installed from source in the image.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row10">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r10c1"><a name="zh-cn_topic_mindspore_a5_pkg_r10c1"></a>mindspore-{version}-cp{py}-cp{py}-linux_{arch}.whl</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r10c2"><a name="zh-cn_topic_mindspore_a5_pkg_r10c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r10c3"><a name="zh-cn_topic_mindspore_a5_pkg_r10c3"></a>MindSpore training framework.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r10c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r10c4p1"></a>Obtain the wheel package matching the Atlas 950 SuperPoD (Liquid-Cooled) from the <a href="https://www.mindspore.cn/versions" target="_blank" rel="noopener noreferrer">MindSpore download page</a> and place it in the "v26.3.0/pkgs/wheels/" directory.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row11">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r11c1"><a name="zh-cn_topic_mindspore_a5_pkg_r11c1"></a>taskd-{version}-py3-none-linux_{arch}.whl</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r11c2"><a name="zh-cn_topic_mindspore_a5_pkg_r11c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r11c3"><a name="zh-cn_topic_mindspore_a5_pkg_r11c3"></a>Resumable-training wheel package of cluster scheduling components.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r11c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r11c4p1"></a>Obtain Ascend-mindxdl-taskd_{version}_linux-{arch}.zip by clicking the <a href="https://www.hiascend.com/en-sg/cann/download?versionId=817&ids=d806%2Ch0501%2Ch0601%2Ch0703" target="_blank" rel="noopener noreferrer">download link</a>, and decompress it to obtain the corresponding wheel package.</p>
</td>
</tr>
<tr id="zh-cn_topic_mindspore_a5_pkg_row12">
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_pkg_r12c1"><a name="zh-cn_topic_mindspore_a5_pkg_r12c1"></a>Dockerfile and script files</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_pkg_r12c2"><a name="zh-cn_topic_mindspore_a5_pkg_r12c2"></a>Yes</p>
</td>
<td class="cellrowborder" valign="top" width="24.55%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_pkg_r12c3"><a name="zh-cn_topic_mindspore_a5_pkg_r12c3"></a>Required for creating the image.</p>
</td>
<td class="cellrowborder" valign="top" width="25.45%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_pkg_r12c4p1"><a name="zh-cn_topic_mindspore_a5_pkg_r12c4p1"></a>See <a href="#section_mindspore_a5_steps">Operation Steps</a>.</p>
</td>
</tr>
</tbody>
</table>

>[!NOTE]
>
>- This chapter uses Python 3.12.4, CANN 9.2.1, MindSpore 2.12.0, MindFormers 2.1.0, and HyperParallel 1.0.0 as an example. The image tag is `mindspore-sample-dl:v26.3.0-cann9.2.1-mindspore2.12.0-950-py3.12-aarch64`. In actual use, modify the related steps according to the actual situation.
>- The versions of MindFormers and HyperParallel must match the MindSpore version. For the matching relationship, see [MindFormers](https://www.mindspore.cn/mindformers/docs/zh-CN/r2.1.0/installation.html).
>- The CANN software package must match the server model. UMDK is an optional component: it is not required when Ascend Docker Runtime is used (the runtime mounts the UMDK/UB user-mode driver files of the host into the training container), and in this case you do not need to prepare this package and should delete the UMDK installation step from the Dockerfile. If it is installed, its version must match the host driver version.
>- MindSpore is installed from a wheel package, and the source code versions of MindFormers and HyperParallel are fixed by commit ID. During image creation, the commit ID currently submitted in the source code repository is verified. If it is inconsistent with the required commit ID, the build is interrupted.

### Operation Steps<a name="section_mindspore_a5_steps"></a>

1. Prepare the software packages as described in [Table 1](#section_mindspore_a5_packages), and place them according to the following directory structure.

    ```text
    mindspore-sample-dl/
    └── v26.3.0/
        ├── Dockerfile.openeuler
        └── pkgs/
            ├── Python-3.12.4.tgz
            ├── umdk-urma-26.06.0-B016.glibc217.aarch64.rpm.tar.gz   # Optional. Not required when Ascend Docker Runtime is used.
            ├── Ascend-cann-toolkit_9.2.1_linux-aarch64.run
            ├── Ascend-cann-950-ops_9.2.1_linux-aarch64.run
            ├── version.info
            ├── ascend_install.info
            └── wheels/
                ├── mindspore-2.12.0-cp312-cp312-linux_aarch64.whl
                └── taskd-26.3.0-py3-none-linux_aarch64.whl
    ```

2. The content of `v26.3.0/Dockerfile.openeuler` in the samples repository is as follows, which is the same as [the file in the sample repository](https://gitcode.com/Ascend/mindcluster-deploy/blob/master/samples/docker/mindspore-sample-dl/v26.3.0/Dockerfile.openeuler).

    ```dockerfile
    # MindSpore 26.3.0 training image (openEuler 24.03 LTS)

    ARG BASE_OS=openeuler/openeuler:24.03-lts
    FROM ${BASE_OS}

    ARG PY_VERSION=3.12.4
    ARG CANN_VERSION=9.2.1
    ARG UMDK_PKG=umdk-urma-26.06.0-B016.glibc217.aarch64.rpm.tar.gz
    ARG TASKD_WHL=taskd-26.3.0-py3-none-linux_aarch64.whl

    ARG MS_VERSION=2.12.0
    ARG MS_WHL=mindspore-2.12.0-cp312-cp312-linux_aarch64.whl
    ARG MF_COMMIT=63ee1d5bed3d46289f0cf50cfce7e7e778cd89c9
    ARG HP_COMMIT=c95c7514053abdd9460b6b55cf4b4021ffbc246d

    ARG NUMPY_VERSION=1.26.4
    ARG SCIPY_VERSION=1.13.1
    ARG PANDAS_VERSION=3.0.6
    ARG PYARROW_VERSION=23.0.1
    ARG DATASETS_VERSION=5.0.1
    WORKDIR /root

    # 1. System dependencies
    RUN set -eux; \
        yum install -y --setopt=tsflags=nodocs \
          unzip shadow util-linux which procps-ng pciutils net-tools numactl-libs \
          libnl3 ca-certificates tar findutils gzip git curl wget cmake patch \
          gcc gcc-c++ make \
          openssl-devel bzip2-devel libffi-devel zlib-devel readline-devel \
          sqlite-devel xz-devel ncurses-devel gdbm-devel \
          gcc-gfortran openblas lapack hdf5 \
          libibverbs librdmacm libibumad rdma-core; \
        yum clean all; rm -rf /var/cache/yum

    # 2. UMDK
    COPY v26.3.0/pkgs/${UMDK_PKG} /tmp/
    RUN set -eux; \
        mkdir -p /tmp/p; tar -mzxf /tmp/${UMDK_PKG} -C /tmp/p; \
        find /tmp/p -name '*.rpm' \( -name '*kmod*' -o -name '*debug*' \) -delete; \
        rpm -ivh --replacepkgs /tmp/p/*.rpm; \
        ldconfig; \
        rm -rf /tmp/p /tmp/${UMDK_PKG}

    # 3. Python
    COPY v26.3.0/pkgs/Python-${PY_VERSION}.tgz /tmp/py.tgz
    RUN set -eux; \
        cd /tmp && tar -xzf py.tgz && cd Python-${PY_VERSION}; \
        ./configure --prefix=/usr/local/python3.12 --enable-shared --with-ensurepip=install; \
        make -j"$(nproc)"; make install; \
        echo /usr/local/python3.12/lib > /etc/ld.so.conf.d/py312.conf && ldconfig; \
        ln -sf /usr/local/python3.12/bin/python3.12 /usr/local/bin/python3; \
        ln -sf /usr/local/python3.12/bin/python3.12 /usr/local/bin/python; \
        ln -sf /usr/local/python3.12/bin/pip3.12 /usr/local/bin/pip3; \
        ln -sf /usr/local/python3.12/bin/pip3.12 /usr/local/bin/pip; \
        rm -rf /tmp/Python-* /tmp/py.tgz

    ENV PATH=/usr/local/python3.12/bin:${PATH}

    # 4. pip repository
    RUN python3 -m pip config set global.index-url https://mirrors.huaweicloud.com/repository/pypi/simple

    # 5. CANN
    ARG CANN_TOOLKIT=Ascend-cann-toolkit_${CANN_VERSION}_linux-aarch64.run
    ARG CANN_OPS=Ascend-cann-950-ops_${CANN_VERSION}_linux-aarch64.run
    COPY v26.3.0/pkgs/${CANN_TOOLKIT} v26.3.0/pkgs/${CANN_OPS} \
         v26.3.0/pkgs/version.info v26.3.0/pkgs/ascend_install.info /opt/pkgs/
    RUN set -eux; \
        getent group 1000 >/dev/null || groupadd -g 1000 HwHiAiUser; \
        id -u HwHiAiUser >/dev/null 2>&1 || \
          useradd -u 1000 -g HwHiAiUser -d /home/HwHiAiUser -m -s /bin/bash HwHiAiUser; \
        mkdir -p /usr/local/Ascend/driver/lib64; \
        cp /opt/pkgs/version.info /usr/local/Ascend/driver/; \
        cp /opt/pkgs/ascend_install.info /etc/; \
        chmod +x /opt/pkgs/*.run; \
        /opt/pkgs/${CANN_TOOLKIT} --install-path=/usr/local/Ascend/ --install --quiet; \
        /opt/pkgs/${CANN_OPS} --install --quiet; \
        rm -rf /opt/pkgs /usr/local/Ascend/driver /etc/ascend_install.info

    ENV PATH=/usr/local/Ascend/cann/bin:${PATH}

    RUN set -eux; \
        python3 -m pip uninstall -y topi hccl || true; \
        python3 -m pip install --no-cache-dir sympy decorator; \
        python3 -m pip install --no-cache-dir /usr/local/Ascend/cann/lib64/hccl-*-py3-none-any.whl

    # 6. Frameworks

    # 6.1 MindSpore
    COPY v26.3.0/pkgs/wheels/${MS_WHL} /opt/wheels/
    RUN set -eux; \
        python3 -m pip install --no-cache-dir "setuptools" "wheel"; \
        python3 -m pip install --no-cache-dir /opt/wheels/${MS_WHL}; \
        python3 -m pip show mindspore | head -2; \
        rm -rf /opt/wheels

    # 6.2 HyperParallel
    RUN set -eux; \
        mkdir -p /tmp/hp-src; cd /tmp/hp-src; \
        git init -q; \
        git remote add origin https://gitcode.com/mindspore/hyper-parallel.git; \
        git fetch --depth 1 origin "${HP_COMMIT}"; \
        git checkout -q FETCH_HEAD; \
        test "$(git rev-parse HEAD)" = "${HP_COMMIT}"; \
        python3 setup.py bdist_wheel -d /tmp/hp; \
        python3 -m pip install --no-cache-dir --no-deps /tmp/hp/*.whl; \
        rm -rf /tmp/hp-src /tmp/hp

    # 6.3 MindFormers
    RUN set -eux; \
        mkdir -p /tmp/mf-src; cd /tmp/mf-src; \
        git init -q; \
        git remote add origin https://gitcode.com/mindspore/mindformers.git; \
        git fetch --depth 1 origin "${MF_COMMIT}"; \
        git checkout -q FETCH_HEAD; \
        test "$(git rev-parse HEAD)" = "${MF_COMMIT}"; \
        python3 setup.py bdist_wheel -d /tmp/mf; \
        M=$(unzip -Z1 /tmp/mf/*.whl | grep 'dist-info/METADATA$' | head -1); \
        unzip -p /tmp/mf/*.whl "$M" | sed -n 's/^Requires-Dist: //p' \
          | grep -v 'extra ==' \
          | grep -vE '^(mindspore|hyper-parallel|pyarrow|datasets)' > /tmp/mf-req.txt; \
        python3 -m pip install --no-cache-dir -r /tmp/mf-req.txt; \
        python3 -m pip install --no-cache-dir --no-deps /tmp/mf/*.whl; \
        rm -rf /tmp/mf-src /tmp/mf /tmp/mf-req.txt

    # 6.4 TaskD
    COPY v26.3.0/pkgs/wheels/${TASKD_WHL} /opt/wheels/
    RUN python3 -m pip install --no-cache-dir /opt/wheels/${TASKD_WHL} "apscheduler<4" && rm -rf /opt/wheels

    # 7. Dependency version locking
    RUN set -eux; \
        python3 -m pip install --no-cache-dir \
          "numpy==${NUMPY_VERSION}" "scipy==${SCIPY_VERSION}" "pandas==${PANDAS_VERSION}" \
          "pyarrow==${PYARROW_VERSION}" "datasets==${DATASETS_VERSION}"; \
        python3 -c 'import numpy, scipy, pandas; print("numpy", numpy.__version__, "| scipy", scipy.__version__, "| pandas", pandas.__version__)'; \
        python3 -c 'import pyarrow, datasets; print("pyarrow", pyarrow.__version__, "| datasets", datasets.__version__)'; \
        python3 -c 'import mindspore, mindformers; print("mindspore", mindspore.__version__, "| mindformers", mindformers.__version__)'

    # 8. Environment self-check
    RUN printf '%s\n' \
          '#!/bin/bash' \
          'source /usr/local/Ascend/cann/set_env.sh' \
          'python3 -m pip list | grep -Ei "mindspore|mindformers|hyper|taskd|numpy|scipy|pandas|pyarrow|datasets"' \
          > /usr/local/bin/ms950-env && chmod 755 /usr/local/bin/ms950-env

    RUN echo "source /usr/local/Ascend/cann/set_env.sh" >> /root/.bashrc

    ENV HCCL_WHITELIST_DISABLE=1 \
        LANG=C.UTF-8 \
        PYTHONUNBUFFERED=1 \
        PATH=/usr/local/python3.12/bin:/usr/local/Ascend/cann/bin:${PATH}

    LABEL org.opencontainers.image.title="mindspore-sample-dl" \
          org.opencontainers.image.version="26.3.0" \
          ai.ascend.cann.version="${CANN_VERSION}" \
          ai.ascend.mindspore.version="${MS_VERSION}" \
          ai.ascend.mindformers.commit="${MF_COMMIT}" \
          ai.ascend.hyper_parallel.commit="${HP_COMMIT}" \
          ai.ascend.taskd.version="26.3.0" \
          ai.ascend.hardware="Atlas 950 SuperPoD"

    CMD ["/bin/bash"]
    ```

3. Go to the `mindspore-sample-dl/` directory and run the following command to build the image. To make the Dockerfile more secure, users can define HEALTHCHECK in it as required. The container health status is checked by running the **HEALTHCHECK** _\[OPTIONS\]_ **CMD** command inside the container. Note that the "." at the end of the command must not be omitted.

    ```bash
    docker build --network=host -f v26.3.0/Dockerfile.openeuler \
      -t mindspore-sample-dl:v26.3.0-cann9.2.1-mindspore2.12.0-950-py3.12-aarch64 .
    ```

>[!NOTE]
> In addition to manually building the image as described above, you can also directly use the out-of-the-box sample image `mindspore-sample-dl:v26.3.0-cann9.2.1-mindspore2.12.0-950-py3.12-aarch64`. The sample image can be obtained from [AscendHub](https://www.hiascend.com/developer/ascendhub) for quick verification.

<a name="section_mindspore_a5_build_image"></a>
<a name="section_mindspore_a5_pull_image"></a>

## Script Adaptation<a name="ZH-CN_TOPIC_0000002511426481-mindspore"></a>

### Process Description<a name="ZH-CN_TOPIC_0000002511346469-mindspore"></a>

The model script can use the resumable training function only after checkpoint adaptation. The general process and logic of script adaptation are shown in [Figure 1](#fig_mindspore_a5_adapt).

**Figure 1**  Script adaptation process

<a name="fig_mindspore_a5_adapt"></a>
![Flowchart of resumable training script adaptation, showing the main steps and sequence for connecting the model script to the resumable training function after checkpoint adaptation](../../../../../figures/scheduling/script-adaptation-process.png "Script adaptation process")

### Adaptation Example<a name="section_mindspore_a5_adapt_example"></a>

This chapter guides users step by step through the adaptation for resumable training.

>[!NOTE]
>
>- The component code shown for resumable training is open-source code. For related security descriptions, see [Security Statement](../../../../07_references/05_appendix.md#ZH-CN_TOPIC_0000002479386374).
>- The model example code below may differ from the actual version. The code of the actual version prevails.
>- Model parameter configurations must be written according to the actual model configuration in the model repository. Improper modifications may cause unpredictable problems.
>- If the error "Failed to bind the IP port. Reason: The IP address and port have been bound already" occurs during training, configure it as follows. For details, see "[HCCL_HOST_SOCKET_PORT_RANGE](https://www.hiascend.com/document/detail/zh/CANNCommunityEdition/920/commlib/hcclug/docs/zh/user_guide/hccl_env/HCCL_HOST_SOCKET_PORT_RANGE.md)" in the *CANN HCCL Collective Communication Library*.
>
>   ```shell
>   export HCCL_HOST_SOCKET_PORT_RANGE="60000-60050"
>   export HCCL_NPU_SOCKET_PORT_RANGE="61000-61050"
>   ```
>
>- If the TaskD component is used and the training container uses the host network, first query the current reserved port configuration by running `sysctl net.ipv4.ip_local_reserved_ports`, and then add reserved ports 9601 and 9602 by running `sysctl -w net.ipv4.ip_local_reserved_ports="xxx,9601,9602"` (where xxx indicates the ports already configured as queried above; omit it if there is none).

For training code and dataset preparation, see the [MindFormers documentation](https://gitcode.com/mindspore/mindformers/blob/master/configs/deepseek4/README.md). The following uses two Atlas 950 SuperPoD (Liquid-Cooled) as an example to describe the specific operation steps.

#### Preparing Code<a name="section_mindspore_a5_prepare_code"></a>

Place the MindFormers code (r2.1.0 branch) in the code directory of the shared storage, which must be visible to both training nodes.

```bash
mkdir -p /data/atlas_dls/public/code
cd /data/atlas_dls/public/code

git clone https://gitcode.com/mindspore/mindformers.git
cd mindformers
git checkout r2.1.0
cd ..
mv mindformers DeepSeekV4_for_MS_code
```

The model configuration used in this chapter is `configs/deepseek4/pretrain_deepseek4_flash_reduction.yaml`. This configuration is a reduced version: compared with the full configuration, it reduces the model scale and the number of training iterations, so that the resumable training process can be completed quickly on a small number of nodes. It is not recommended for formal training. This configuration is delivered with MindFormers and does not need to be prepared separately. For configuration field descriptions, see [DeepSeek-V4 Configuration Description](https://gitcode.com/mindspore/mindformers/blob/master/configs/deepseek4/README.md).

#### Preparing the Dataset<a name="section_mindspore_a5_prepare_data"></a>

This chapter uses the WikiText-103 dataset, which must be converted to the Megatron format before use.

1. Download the dataset. Download `wiki.train.tokens` from [DagsHub](https://dagshub.com/DagsHub/WIkiText-103/src/main/dataset/tokens/wiki.train.tokens) and place it in a server directory, for example, "/data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset".

2. Convert the dataset.
    1. Create a dataset conversion script. Visit the MindFormers repository [How to Convert the wiki Dataset to the jsonl Format](https://gitee.com/mindspore/mindformers/issues/ICOKGY), copy the script content from the comments, and save it as "/data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset/gen_wiki_json.py".

    2. Download the tokenizer file. Download the tokenizer file from [DeepSeek-V4-Flash](https://huggingface.co/deepseek-ai/DeepSeek-V4-Flash) (the tokenizers of DeepSeek-V4-Pro and DeepSeek-V4-Flash are the same) and place it in a server directory, for example, "/data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset/DeepSeek-V4-Flash".

    3. Convert the dataset.
        1. Start the container and mount the required files.

            ```shell
            docker run -it -v /data/atlas_dls/public/code/:/data/atlas_dls/public/code/ mindspore-sample-dl:v26.3.0-cann9.2.1-mindspore2.12.0-950-py3.12-aarch64 bash
            ```

        2. Run the conversion script to convert `wiki.train.tokens` to the jsonl format.

            ```shell
            cd /data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset
            python gen_wiki_json.py --input wiki.train.tokens --output wiki.jsonl
            ```

        3. Convert the jsonl data to the bin format.

            >[!NOTE]
            >In MindFormers 2.1.0 used by the current example, `toolkit/data_preprocess/megatron/preprocess_indexed_dataset.py` has a defect: both the `split_sentences` and `process_json_file` methods place `encoder = Encoder(self.args)` after the `with multiprocessing.Pool(self.workers, initializer=encoder.initializer)` statement, so the conversion fails because `encoder` is not defined yet. When using version 2.1.0, move `encoder = Encoder(self.args)` before the `with` statement in both methods, and then run the conversion command below. Later versions will use MindFormers 2.2.0, which no longer requires this modification.

            ```shell
            cd /data/atlas_dls/public/code/DeepSeekV4_for_MS_code
            python toolkit/data_preprocess/megatron/preprocess_indexed_dataset.py \
              --input /data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset/wiki.jsonl \
              --output-prefix /data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset/wiki103-megatron \
              --tokenizer-type HuggingFaceTokenizer \
              --tokenizer-dir /data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset/DeepSeek-V4-Flash
            ```

3. After the command is complete, `wiki103-megatron_text_document.bin` and `wiki103-megatron_text_document.idx` are generated in the `/data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset` directory. When specifying the dataset path, use `/data/atlas_dls/public/code/DeepSeekV4_for_MS_code/dataset/wiki103-megatron_text_document` without the file name extension.

#### Planning the Shared Storage Directory<a name="section_mindspore_a5_storage"></a>

The code, dataset, checkpoints, and logs are all stored in the same shared directory, which must be readable and writable by both training nodes. The example directory structure is as follows.

```text
/data/atlas_dls/public/code/DeepSeekV4_for_MS_code/
├── configs/deepseek4/
│   └── pretrain_deepseek4_flash_reduction.yaml   # Model configuration
├── scripts/
│   ├── msrun_launcher.sh                         # Launch script (replaced)
│   └── msrun_launcher.sh.bak                     # Backup of the original launch script
├── manager.py                                    # TaskD Manager
├── dataset/
│   ├── wiki.train.tokens                         # Raw dataset
│   ├── gen_wiki_json.py                          # Script for converting to the jsonl format
│   ├── wiki.jsonl                                # Intermediate result
│   ├── DeepSeek-V4-Flash/                        # Tokenizer files
│   └── wiki103-megatron_text_document.bin/.idx   # Dataset in the Megatron format
├── alllogs/                                      # Training logs (subdirectories by MINDX_TASK_ID, containing plogs/taskd/traininglog)
└── output/
    └── checkpoint/                               # Periodic checkpoints
```

>[!NOTE]
>
>- `/data/atlas_dls/public/code/DeepSeekV4_for_MS_code` must reside on NFS or a parallel file system and be visible to both nodes. Otherwise, the checkpoint cannot be read after a Pod is re-created.
>- The job YAML in this document uses an `nfs` volume to mount the preceding directory. Fill in the server address and path according to the actual environment. If the directory has been mounted at the same path on both nodes, `hostPath` can also be used.
>- The job YAML also mounts the `dataset` in the preceding directory separately as `/job/data` in the container. Therefore, the dataset path in the model configuration is written as `/job/data/wiki103-megatron_text_document`. If the dataset is not mounted separately in your environment, use `/job/code/dataset/wiki103-megatron_text_document` instead.
>- On the first startup, the `checkpoint` directory can be empty, which is equivalent to training from scratch.

#### Launch Script<a name="section_mindspore_a5_launcher"></a>

Place the `msrun_launcher.sh` in [MindCluster-Samples](https://gitcode.com/Ascend/mindcluster-deploy/tree/master/samples/train/resumable-training/fault-tolerance/ranktable/mindspore/DeepSeekV4) in the `scripts/` directory of the MindFormers repository, replacing the script with the same name. To avoid losing the original script, rename it as a backup first.

```shell
cd /data/atlas_dls/public/code/DeepSeekV4_for_MS_code/scripts
mv msrun_launcher.sh msrun_launcher.sh.bak
# Then place the new msrun_launcher.sh in this directory
```

If the value of the "hostNetwork" parameter in the training job YAML is "false", set the value of "GLOO_SOCKET_IFNAME" in the launch script to "eth0". Example:

```shell
export GLOO_SOCKET_IFNAME=eth0  #eth0 is a network interface that can communicate within the container
export HCCL_SOCKET_IFNAME=eth0
```

Then modify other parameters in the launch script according to the actual situation, such as the network interface `enp194s0f0`, the log path, and the model configuration in the execution command.

In addition, the container startup command in the job YAML must pass the training command as a parameter to the launch script, for example:

```shell
bash /job/code/scripts/msrun_launcher.sh "python run_mindformer.py --config configs/deepseek4/pretrain_deepseek4_flash_reduction.yaml --mode 1"
```

#### TaskD Manager<a name="section_mindspore_a5_manager"></a>

To complete pod-level rescheduling with TaskD, you also need to start TaskD Manager.

1. Create a `manager.py` file and place it in the current directory when the training script is called. The content of `manager.py` is as follows.

    ```python
    from taskd.api import init_taskd_manager, start_taskd_manager
    import os

    job_id = os.getenv("MINDX_TASK_ID")
    node_nums = XX         # Total number of task nodes, filled in by the user
    proc_per_node = XX     # Number of training processes per node, filled in by the user

    init_taskd_manager({"job_id": job_id, "node_nums": node_nums, "proc_per_node": proc_per_node})
    start_taskd_manager()
    ```

    >[!NOTE]
    >
    >For detailed parameter descriptions in `manager.py`, see [def init_taskd_manager(config:dict) -> bool](../../../../06_api/07_taskd/04_taskd_manager_apis.md#ZH-CN_TOPIC_0000002479386834).

2. Add the following code to the training script to start TaskD Manager. The first two statements configure the path of `libtaskd.so` (after TaskD installation) to the `LD_PRELOAD` environment variable. If the two statements do not take effect, run `pip show taskd` to obtain the `Location` value, append `/taskd/python/cython_api/libs/libtaskd.so`, and set it with `export`. Insert the following code before `# Init msrun Command` in the launch script `msrun_launcher.sh`. Training is started with `exec msrun` after that position, so the statements after it are not executed.

    ```shell
    # ↓↓↓ Added code: insert before "# Init msrun Command" ↓↓↓
    TASKD_SO_PATH="$(pip show taskd | awk '/^Location: / {print $2"/taskd/python/cython_api/libs/libtaskd.so"}')"
    export LD_PRELOAD=$TASKD_SO_PATH:$LD_PRELOAD
    export TASKD_PROCESS_ENABLE="on"
    if [[ "${MS_SCHED_HOST}" == "${POD_IP}" ]]; then
        python /job/code/manager.py 2>> /job/code/alllogs/$MINDX_TASK_ID/taskd/error.log &   # The actual execution path of manager.py depends on the current path. The error.log path must be created in advance.
    fi
    # ↑↑↑ End of added code ↑↑↑
    ```

3. Modify the training job YAML to add container ports, and add port 9601 used by TaskD communication under all Pods (skip this step if the port already exists).

    ```yaml
    ...
            spec:
              containers:
                ...
                ports:
                  - containerPort: 9601
                    name: taskd-port
    ...
    ```

#### Model Configuration and Resumable Training<a name="section_mindspore_a5_ckpt"></a>

1. Open the model configuration file in the code directory.

    ```shell
    cd /data/atlas_dls/public/code/DeepSeekV4_for_MS_code
    vi configs/deepseek4/pretrain_deepseek4_flash_reduction.yaml
    ```

2. Press "i" to enter edit mode, and modify the following configurations.

    1. Change the dataset path to the Megatron-format dataset path in actual use, without the file name extension.

        ```yaml
        train_dataset: &train_dataset
          dataloader:
            ...
              data_path:
                - '1'
                - "/job/data/wiki103-megatron_text_document"
        ```

    2. For 2-node 16-device training, set `global_batch_size` to 16.

        ```yaml
        training:
          local_batch_size: 1
          global_batch_size: 16
        ```

    3. To enable periodic checkpoint saving and resumable training, enable `enable_save`, and set the save path, load path, and save interval.

        ```yaml
        checkpoint:
          enable_save: True
          save_path: "/job/code/output/checkpoint"
          load_path: "/job/code/output/checkpoint"
          save_interleaved_steps: 50
          no_load_optim: False
        ```

        - `save_path` is the directory for saving periodic checkpoints, and `load_path` is the directory for loading checkpoints during resumable training. Configure them as the same directory. At the start of training, the latest checkpoint is located and loaded from the `load_path` directory according to the record in `latest_checkpointed_iteration.txt`. If the directory is empty or no available checkpoint exists, training starts from scratch.
        - `save_interleaved_steps` is the checkpoint save interval (unit: steps). The example saves a checkpoint every 50 steps. The default value of MindFormers is 1000, which can be adjusted according to the training scale.
        - `no_load_optim` must be explicitly set to `False` for resumable training, which means the optimizer state is also restored when the checkpoint is loaded, ensuring that the training curve after resumption is consistent with that before the interruption. If it is set to `True`, only model weights are loaded and the optimizer state is not loaded, so true resumable training cannot be achieved (it is equivalent to restarting training with only the weights loaded).

3. Press "Esc", enter `:wq!`, and press "Enter" to save and exit.

>[!NOTE]
>
>- After modifying the configuration file, the model configuration path in the launch script or job YAML must be consistent with the actual file name.
>- The above parallel configuration applies to 2 nodes with 16 devices in total. If the number of nodes or devices changes, adjust parallel parameters such as `expert_parallel` and `data_parallel_shard` accordingly.

## Preparing the Job YAML<a name="ZH-CN_TOPIC_0000002511426415-mindspore"></a>

The cluster scheduling components provide training job YAML examples. Users must select the corresponding YAML example based on the function, model type, training framework, and job type used, and modify it according to the actual environment before use.

**Table 2** Training job YAML examples

<a name="zh-cn_topic_mindspore_a5_yaml_table"></a>
<table><thead align="left"><tr id="zh-cn_topic_mindspore_a5_yaml_row_head">
<th class="cellrowborder" valign="top" width="12%" id="mcps1.2.5.1.1"><p id="zh-cn_topic_mindspore_a5_yaml_ph1"><a name="zh-cn_topic_mindspore_a5_yaml_ph1"></a>Job Type</p>
</th>
<th class="cellrowborder" valign="top" width="24%" id="mcps1.2.5.1.2"><p id="zh-cn_topic_mindspore_a5_yaml_ph2"><a name="zh-cn_topic_mindspore_a5_yaml_ph2"></a>Hardware Model</p>
</th>
<th class="cellrowborder" valign="top" width="12%" id="mcps1.2.5.1.3"><p id="zh-cn_topic_mindspore_a5_yaml_ph3"><a name="zh-cn_topic_mindspore_a5_yaml_ph3"></a>Training Framework</p>
</th>
<th class="cellrowborder" valign="top" width="16%" id="mcps1.2.5.1.4"><p id="zh-cn_topic_mindspore_a5_yaml_ph4"><a name="zh-cn_topic_mindspore_a5_yaml_ph4"></a>Model</p>
</th>
<th class="cellrowborder" valign="top" width="18%" id="mcps1.2.5.1.5"><p id="zh-cn_topic_mindspore_a5_yaml_ph5"><a name="zh-cn_topic_mindspore_a5_yaml_ph5"></a>YAML File</p>
</th>
<th class="cellrowborder" valign="top" width="18%" id="mcps1.2.5.1.6"><p id="zh-cn_topic_mindspore_a5_yaml_ph6"><a name="zh-cn_topic_mindspore_a5_yaml_ph6"></a>Description</p>
</th>
</tr>
</thead>
<tbody>
<tr id="zh-cn_topic_mindspore_a5_yaml_row1">
<td class="cellrowborder" valign="top" width="12%" headers="mcps1.2.5.1.1 "><p id="zh-cn_topic_mindspore_a5_yaml_r1c1"><a name="zh-cn_topic_mindspore_a5_yaml_r1c1"></a>Ascend Job</p>
</td>
<td class="cellrowborder" valign="top" width="24%" headers="mcps1.2.5.1.2 "><p id="zh-cn_topic_mindspore_a5_yaml_r1c2"><a name="zh-cn_topic_mindspore_a5_yaml_r1c2"></a>Atlas 950 SuperPoD (Liquid-Cooled)</p>
</td>
<td class="cellrowborder" valign="top" width="12%" headers="mcps1.2.5.1.3 "><p id="zh-cn_topic_mindspore_a5_yaml_r1c3"><a name="zh-cn_topic_mindspore_a5_yaml_r1c3"></a>MindSpore</p>
</td>
<td class="cellrowborder" valign="top" width="16%" headers="mcps1.2.5.1.4 "><p id="zh-cn_topic_mindspore_a5_yaml_r1c4"><a name="zh-cn_topic_mindspore_a5_yaml_r1c4"></a>DeepSeek-V4-Flash</p>
</td>
<td class="cellrowborder" valign="top" width="18%" headers="mcps1.2.5.1.5 "><p id="zh-cn_topic_mindspore_a5_yaml_r1c5"><a name="zh-cn_topic_mindspore_a5_yaml_r1c5"></a><a href="https://gitcode.com/Ascend/mindcluster-deploy/blob/master/samples/train/resumable-training/fault-tolerance/ranktable/mindspore/DeepSeekV4/yamls/ms_multinodes_acjob_950_superpod.yaml" target="_blank" rel="noopener noreferrer">ms_multinodes_acjob_950_superpod.yaml</a></p>
</td>
<td class="cellrowborder" valign="top" width="18%" headers="mcps1.2.5.1.6 "><p id="zh-cn_topic_mindspore_a5_yaml_r1c6"><a name="zh-cn_topic_mindspore_a5_yaml_r1c6"></a>By default, the example uses a 2-node 16-device job.</p>
</td>
</tr>
</tbody>
</table>

>[!NOTE]
>
>If DPU job scheduling is required, see [DPU Job Scheduling](../../../03_basic_scheduling/06_dpu_scheduling.md) and modify the job YAML as required.

## Delivering a Job<a name="ZH-CN_TOPIC_0000002479226548-mindspore"></a>

In the example YAML, the job is deployed in the default namespace. This chapter uses the MindSpore framework as an example to deliver a training job.

1. Log in to the management node and go to the path where the YAML file is located.

2. On the management node, run the following command to deliver the training job using the YAML.

    ```shell
    kubectl apply -f XXX.yaml
    ```

    Example:

    ```shell
    kubectl apply -f ms_multinodes_acjob_950_superpod.yaml
    ```

    The command output is as follows:

    ```output
    configmap/reset-config-default-test-mindspore created
    ascendjob.mindxdl.gitee.com/default-test-mindspore created
    ```

## Viewing Job Processes<a name="ZH-CN_TOPIC_0000002511426461-mindspore"></a>

After a training job is delivered successfully, it runs normally. You can check the training job status as follows.

**Viewing All Training Jobs**

To view all training jobs running on the current node, perform the following steps.

1. Log in to the management node and go to the path where the YAML file is located.

2. Run the following command to view the training job status.

    ```shell
    kubectl get pod -A -o wide
    ```

    The command output is as follows.

    ```output
    NAMESPACE   NAME                                 READY   STATUS    RESTARTS   AGE   IP             NODE
    default     default-test-mindspore-scheduler-0   1/1     Running   0          60s   xx.xx.xx.xxx   node1
    default     default-test-mindspore-worker-0      1/1     Running   0          60s   xx.xx.xx.xxx   node2
    ```

**Viewing the Training Job of a Single Pod**

To view the training jobrunning on one Pod, perform the following steps.

Run the following command to view the training job status.

```shell
kubectl logs default-test-mindspore-worker-0 -n default -f
```

The command output is as follows. The presence of loss indicates that the job is running normally.

![Example command output of kubectl logs showing Pod training logs, where the presence of iteration and loss entries indicates that the training job is running normally](../../../../../figures/scheduling/mindspore-training-log-loss.png)

**Checking Whether Checkpoint Files Exist**

The fault recovery function is implemented by referencing checkpoint files. Users need to check whether checkpoint files exist on the storage node.

You can wait until the training job runs longer than the configured checkpoint save period, and then check whether periodic checkpoint files exist in the save path. Perform the following steps.

1. Log in to the storage node and run the following command to go to the checkpoint save path.

    ```shell
    cd /data/atlas_dls/public/code/DeepSeekV4_for_MS_code/output/checkpoint
    ```

2. Run the following command to check whether periodic checkpoint files exist in the current directory.

    ```shell
    ll ./
    ```

    The command output is as follows, indicating that periodic checkpoint files exist.

    ```output
    total 8
    drwxr-xr-x 18 root root 8192 Nov 10 10:39 iter_0000100
    -rw-r--r--  1 root root    2 Nov 10 10:39 latest_checkpointed_iteration.txt
    ```

## Constructing a Fault and Verifying Fault Handling<a name="section_mindspore_a5_verify"></a>

This chapter provides verification methods for job-level rescheduling and pod-level rescheduling. Users can quickly jump to the corresponding verification section based on the fault handling policy configured in the job YAML.

**Quick Navigation**

- [Verifying Job-Level Rescheduling](#verifying-job-level-rescheduling)
- [Verifying Pod-Level Rescheduling](#verifying-pod-level-rescheduling)

### Verifying Job-Level Rescheduling<a name="verifying-job-level-rescheduling"></a>

**Test Preparation**

Add the job-level rescheduling configuration to the job YAML for basic scheduling. For configuration details, see [Configuring Job-Level Rescheduling](../02_configuration/01_configuring_fault_handling_policies.md#ZH-CN_TOPIC_0000002479226580). For principles, see [Job-Level Rescheduling](../01_solutions_principles/01_fault_handling.md#ZH-CN_TOPIC_0000002479226586).

**Test Operations**

1. Deliver a job.

    ```bash
    kubectl apply -f ms_multinodes_acjob_950_superpod.yaml
    ```

    >[!NOTE]
    >
    >- Replace `ms_multinodes_acjob_950_superpod.yaml` with the actual job YAML file.
    >- The job Pod names and namespace vary with the configuration in the job YAML. `default-test-mindspore-` and `default` below are example values, and the actual values vary with the configuration in the job YAML.

2. View the job status and UID.
    1. View the job status.

        ```bash
        kubectl get pod -A -o wide
        ```

        The command output is as follows. `STATUS` being `Running` indicates that the job is running normally.

        ```output
        NAMESPACE   NAME                                 READY   STATUS    RESTARTS   AGE   IP             NODE
        default     default-test-mindspore-scheduler-0   1/1     Running   0          60s   xx.xx.xx.xxx   node1
        default     default-test-mindspore-worker-0      1/1     Running   0          60s   xx.xx.xx.xxx   node2
        ```

    2. View the UIDs of the two Pods.

        ```bash
        kubectl get pod default-test-mindspore-scheduler-0 -n default -o jsonpath='{.metadata.uid}'
        kubectl get pod default-test-mindspore-worker-0 -n default -o jsonpath='{.metadata.uid}'
        ```

        The command output is as follows:

        ```output
        7286faf8-f029-450a-b302-5e6e94d4346c
        997add9e-6115-456c-9e8e-e05e4b70bb12
        ```

3. Construct a fault.
    1. Query the training processes on the Scheduler Pod (rank 0).

        ```bash
        kubectl exec -it default-test-mindspore-scheduler-0 -n default -- npu-smi info
        ```

    2. Terminate one of the training processes to simulate a service-plane fault.

        ```bash
        kubectl exec -it default-test-mindspore-scheduler-0 -n default -- \
          bash -c "npu-smi info | grep python | awk '{print \$5}' | head -1 | xargs kill -9"
        ```

4. Observe the rescheduling process.

    Monitor the status changes of the two Pods of the job.

    ```bash
    kubectl get pod -A -o wide -w | grep default-test-mindspore
    ```

    The two Pods of the job go through Terminating→Pending→ContainerCreating→Running and then run normally, indicating that job rescheduling is successful.

**Expected Result**

1. View the job status and UID.
    1. View the job status.

        ```bash
        kubectl get pod -A -o wide
        ```

        The command output is as follows. `STATUS` being `Running` indicates that the job is running normally.

        ```output
        NAMESPACE   NAME                                 READY   STATUS    RESTARTS   AGE   IP             NODE
        default     default-test-mindspore-scheduler-0   1/1     Running   0          66s   xx.xx.xx.xxx   node1
        default     default-test-mindspore-worker-0      1/1     Running   0          31s   xx.xx.xx.xxx   node2
        ```

    2. View the UIDs of the two Pods again.

        ```bash
        kubectl get pod default-test-mindspore-scheduler-0 -n default -o jsonpath='{.metadata.uid}'
        kubectl get pod default-test-mindspore-worker-0 -n default -o jsonpath='{.metadata.uid}'
        ```

        The command output is as follows. The UIDs of both Pods of the job change, indicating that both Pods have been rescheduled, that is, job-level rescheduling is triggered:

        ```output
        2a24eee8-88f1-4107-bc9d-dabcfb09dea9
        074f9f9c-35f1-4b9e-9298-5b2bcf3759e7
        ```

### Verifying Pod-Level Rescheduling<a name="verifying-pod-level-rescheduling"></a>

**Test Preparation**

Add the pod-level rescheduling configuration to the job YAML for basic scheduling. For configuration details, see [Configuring Pod-Level Rescheduling](../02_configuration/01_configuring_fault_handling_policies.md#ZH-CN_TOPIC_0000002479226508). For principles, see [Pod-Level Rescheduling](../01_solutions_principles/01_fault_handling.md#ZH-CN_TOPIC_0000002511346429).

>[!NOTE]
>
>- Be sure to construct the fault on a Worker Pod (rank 1). A fault on the rank 0 Pod directly triggers job-level rescheduling, so the pod-level rescheduling behavior cannot be observed.
>- When `pod-rescheduling` is not enabled, any Pod fault is handled as job-level rescheduling.

**Test Operations**

1. Deliver a job.

    ```bash
    kubectl apply -f ms_multinodes_acjob_950_superpod.yaml
    ```

    >[!NOTE]
    >
    >- Replace `ms_multinodes_acjob_950_superpod.yaml` with the actual job YAML file.
    >- The job Pod names and namespace vary with the configuration in the job YAML. `default-test-mindspore-` and `default` below are example values, and the actual values vary with the configuration in the job YAML.

2. View the job status and UID.
    1. View the job status.

        ```bash
        kubectl get pod -A -o wide
        ```

        The command output is as follows. `STATUS` being `Running` indicates that the job is running normally.

        ```output
        NAMESPACE   NAME                                 READY   STATUS    RESTARTS   AGE   IP             NODE
        default     default-test-mindspore-scheduler-0   1/1     Running   0          60s   xx.xx.xx.xxx   node1
        default     default-test-mindspore-worker-0      1/1     Running   0          60s   xx.xx.xx.xxx   node2
        ```

    2. View the UIDs of the two Pods.

        ```bash
        kubectl get pod default-test-mindspore-scheduler-0 -n default -o jsonpath='{.metadata.uid}'
        kubectl get pod default-test-mindspore-worker-0 -n default -o jsonpath='{.metadata.uid}'
        ```

        The command output is as follows:

        ```output
        de1f8848-ed88-4e18-abda-7abc8dbede87
        47291595-85b0-47ff-8393-c922d0e2dfb2
        ```

3. Construct a fault.
    1. Query the training processes on the Worker Pod (rank 1).

        ```bash
        kubectl exec -it default-test-mindspore-worker-0 -n default -- npu-smi info
        ```

    2. Terminate one of the training processes to simulate a service-plane fault.

        ```bash
        kubectl exec -it default-test-mindspore-worker-0 -n default -- \
          bash -c "npu-smi info | grep python | awk '{print \$5}' | head -1 | xargs kill -9"
        ```

4. Observe the rescheduling process.

    Monitor the status changes of the two Pods of the job.

    ```bash
    kubectl get pod -A -o wide -w | grep default-test-mindspore
    ```

    The faulty Pod goes through Error→Terminating→Pending→ContainerCreating→Running and then runs normally, while the status of the non-faulty Scheduler Pod remains unchanged, indicating that pod rescheduling is successful.

**Expected Result**

1. View the job status and UID.
    1. View the job status.

        ```bash
        kubectl get pod -A -o wide
        ```

        The command output is as follows. `STATUS` being `Running` indicates that the job is running normally.

        ```output
        NAMESPACE   NAME                                 READY   STATUS    RESTARTS   AGE   IP             NODE
        default     default-test-mindspore-scheduler-0   1/1     Running   0          66s   xx.xx.xx.xxx   node1
        default     default-test-mindspore-worker-0      1/1     Running   0          31s   xx.xx.xx.xxx   node2
        ```

    2. View the UIDs of the two Pods again.

        ```bash
        kubectl get pod default-test-mindspore-scheduler-0 -n default -o jsonpath='{.metadata.uid}'
        kubectl get pod default-test-mindspore-worker-0 -n default -o jsonpath='{.metadata.uid}'
        ```

        The command output is as follows. The UID of the default-test-mindspore-scheduler-0 Pod remains unchanged, while the UID of the default-test-mindspore-worker-0 Pod changes, indicating that only the faulty Pod (default-test-mindspore-worker-0) has been rescheduled, that is, pod-level rescheduling is triggered:

        ```output
        de1f8848-ed88-4e18-abda-7abc8dbede87
        6eb3c217-3b63-457a-9010-9d236d281634
        ```

## Deleting a Job<a name="ZH-CN_TOPIC_0000002479386566-mindspore"></a>

**Operation Steps<a name="section_mindspore_a5_delete"></a>**

Run the following command in the YAML directory where the job is delivered to delete the corresponding training job.

```shell
kubectl delete -f ms_multinodes_acjob_950_superpod.yaml
```

The command output is as follows:

```output
configmap "reset-config-default-test-mindspore" deleted
ascendjob.mindxdl.gitee.com "default-test-mindspore" deleted
```

## Operation and Maintenance<a name="ZH-CN_TOPIC_0000002479386520"></a>

**Prerequisites<a name="section_mindspore_a5_maintain_pre"></a>**

This function applies only to specific scenarios where the user needs to use the rescheduling function and the autoStowing parameter (this field has been deprecated) is set to false in the startup YAML of Ascend Device Plugin.

**Operation Methods<a name="section_mindspore_a5_maintain_op"></a>**

- You can run the following command to put chips whose health status has recovered from unhealthy to healthy back into the resource pool.

    ```shell
    kubectl label nodes {node_name} huawei.com/NPU-Recover-
    ```

    After the command is executed, the "**huawei.com/NPU-Recover**" label is deleted, and the chips in the label are put back into the resource pool for program scheduling.

    >[!NOTE]
    >This command is used only to clear Recover label information. Do not use it to add labels.

- You can run the following command to put chips whose parameter-plane network health status has recovered from unhealthy to healthy back into the resource pool.

    ```shell
    kubectl label nodes {node_name} huawei.com/NPU-NetworkRecover-
    ```

    After the command is executed, the "**huawei.com/NPU-NetworkRecover**" label is deleted, and the corresponding chips in "**huawei.com/NPU-NetworkUnhealthy**" are also cleared.

    >[!NOTE]
    >This command is used only to clear NetworkRecover label information. Do not use it to add labels.
