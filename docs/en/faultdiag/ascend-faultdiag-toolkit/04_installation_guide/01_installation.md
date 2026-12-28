# Installation

This section describes the installation process of the ascend-fd-tk tool.

## Before You Begin

- The ascend-fd-tk tool requires Python 3.8 or later. Before installation, check whether the Python version meets the requirement.
- Before installation, check whether the remaining drive space is sufficient (5 GB or more is recommended).
- Before installation, confirm that the network connection is normal. The installation process requires an internet connection to download third-party dependency libraries.
- The installation process has declared the relevant third-party library dependencies and verified the minimum compatible versions.
- The installation steps on Windows are similar to those on Linux. Refer to the following steps (on Linux, run the `unzip` command to decompress; on Windows, decompress manually). Using the tool on Windows is a beta feature and is not recommended for production environments.

## Installation Steps

### 1. Obtain the Wheel Package

Refer to this chapter to obtain the required software packages. Downloading the binary software indicates that you agree to the terms and conditions of the [Software License Agreement 2.0](https://www.hiascend.com/en/legal/softlicense). Downloading the source software indicates that you agree to the terms and conditions of Apache License Version 2.0.

Obtain the Wheel package in either of the following ways.

**Method 1: Download from a release**

| Package                                                | Subfile                                                         | Description          | Link                                                         |
|-------------------------------------------------------|-----------------------------------------------------------------|-------------|--------------------------------------------------------------|
| `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip` | `ascend_faultdiag_toolkit-{version}-py3-none-any.whl`          | ascend-fd-tk installation package | [Download link](https://gitcode.com/Ascend/mind-cluster/releases/v26.3.0) |

>[!NOTE]
>
> - `{version}` is the software package version number, which defaults to the latest version.
> - `{arch}` is the software package architecture, which can be `x86_64` or `aarch64`. Modify it as needed. You can run the `arch` command to check it.
> - The ascend-fd-tk wheel package is architecture-independent.
> - To prevent the software package from being maliciously tampered with during transfer or storage, you are advised to verify the checksum of the software package. To verify the checksum, see [Software Package Checksum Verification](#reference).

Decompress to obtain the wheel package:

```bash
# Decompress
unzip Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip
# Obtain the wheel package: ascend_faultdiag_toolkit-{version}-py3-none-any.whl
```

**Method 2: Build from source code**

Use `pip` to install the third-party dependency libraries required for compilation:

```bash
pip3 install 'setuptools>=60.3.0' 'wheel>=0.45.1'
```

Clone the source code and compile it into a package:

```bash
git clone https://gitcode.com/Ascend/mind-cluster.git
cd mind-cluster/component/ascend-faultdiag/toolkit_src
# Specify the version number before building and packaging.
python3 setup.py --version {version} bdist_wheel
```

>[!NOTE]
>
> - `{version}` is the version number and must be replaced with the actual version, for example, `1.0.0`. `setuptools` attempts to parse this string. If a non-standard format such as the `v` prefix is detected, `setuptools` usually removes the prefix automatically and normalizes the string to a standard version number format.
> - The wheel package name is generated according to the wheel standard: `ascend_faultdiag_toolkit-{version}-py3-none-any.whl`, for example, `ascend_faultdiag_toolkit-1.0.0-py3-none-any.whl`.

The generated wheel package is located in the `dist/` directory:

```text
dist/ascend_faultdiag_toolkit-{version}-py3-none-any.whl
```

### 2. Installing the Wheel Package

Install the following third-party dependency libraries. During the installation process, the required third-party dependency libraries are automatically downloaded from the network.

| Dependency | Version Requirement | Purpose |
|------|----------|------|
| `paramiko` | \>= 3.0.0 | Online collection via SSH |
| `scp` | \>= 0.14.0 | Remote file transfer (for BMC log retrieval) |
| `cryptography` | \>= 41.0.0 | Connection configuration encryption |
| `openpyxl` | \>= 3.1.0 | `.xlsx` file parsing and Excel report generation |

Install the package:

```bash
pip3 install ascend_faultdiag_toolkit-{version}-py3-none-any.whl
```

Output if installation succeeds:

```output
Successfully installed ascend-faultdiag-toolkit-{version}
```

### 3. Verify the Installation

Run the `about` command to view the version information. If the command is executed successfully and returns `MindCluster ascend-faultdiag-toolkit version: {version_number}`, the installation is successful.

```bash
ascend-fd-tk about
```

## Reference

**Software package checksum verification steps**:

1. Download the [Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip.sha256sum](https://gitcode.com/Ascend/mind-cluster/releases/v26.3.0) file.

2. Place `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip.sha256sum` and `Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip` in the same directory, and run the following command to perform verification.

    ```bash
    sha256sum -c Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip.sha256sum
    ```

3. Check the verification result.

    The following output example indicates that the software package has passed verification.

    ```output
    Ascend-mindxdl-faultdiag_{version}_linux-{arch}.zip: OK
    ```
