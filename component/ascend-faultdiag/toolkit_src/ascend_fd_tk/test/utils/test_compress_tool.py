#!/usr/bin/env python3
# -*- coding: utf-8 -*-
# Copyright 2026 Huawei Technologies Co., Ltd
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
# ==============================================================================

"""utils.compress_tool 递归解压工具单元测试。"""

import io
import os
import tarfile
import tempfile
import unittest
import zipfile

from ascend_fd_tk.utils.compress_tool import CompressTool


class TestExtractZipRecursive(unittest.TestCase):
    def test_extract_simple_zip(self):
        with tempfile.TemporaryDirectory() as tmp:
            zip_path = os.path.join(tmp, "a.zip")
            with zipfile.ZipFile(zip_path, "w") as zf:
                zf.writestr("inner.txt", "data")
            result = CompressTool.extract_zip_recursive(zip_path, max_depth=1)
            self.assertEqual(result, 0)
            self.assertTrue(os.path.exists(os.path.join(tmp, "a", "inner.txt")))

    def test_extract_target_already_exists(self):
        with tempfile.TemporaryDirectory() as tmp:
            zip_path = os.path.join(tmp, "a.zip")
            os.makedirs(os.path.join(tmp, "a"))
            self.assertEqual(CompressTool.extract_zip_recursive(zip_path, max_depth=1), 0)

    def test_invalid_zip_returns_zero(self):
        with tempfile.TemporaryDirectory() as tmp:
            zip_path = os.path.join(tmp, "bad.zip")
            with open(zip_path, "w", encoding="utf-8") as f:
                f.write("not a zip")
            self.assertEqual(CompressTool.extract_zip_recursive(zip_path, max_depth=1), 0)


class TestExtractTarGz(unittest.TestCase):
    def test_extract_tar_gz(self):
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "a.tar.gz")
            data = b"content"
            info = tarfile.TarInfo("file.txt")
            info.size = len(data)
            with tarfile.open(tar_path, "w:gz") as tar:
                tar.addfile(info, io.BytesIO(data))
            result = CompressTool.extract_tar_gz(tar_path, tmp)
            self.assertTrue(result)
            self.assertTrue(os.path.exists(os.path.join(tmp, "a", "file.txt")))

    def test_invalid_tar_gz_returns_false(self):
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "bad.tar.gz")
            with open(tar_path, "w", encoding="utf-8") as f:
                f.write("bad")
            self.assertFalse(CompressTool.extract_tar_gz(tar_path, tmp))

    def test_extract_target_already_exists_returns_true(self):
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "a.tar.gz")
            os.makedirs(os.path.join(tmp, "a"))
            self.assertTrue(CompressTool.extract_tar_gz(tar_path, tmp))

    def test_tar_gz_blocks_parent_traversal(self):
        """含 ../ 成员的归档不得写到解压目录之外，正常成员仍需解压。"""
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "evil.tar.gz")
            with tarfile.open(tar_path, "w:gz") as tar:
                self._add_file(tar, "../evil.txt", b"pwned")
                self._add_file(tar, "good.txt", b"ok")
            self.assertTrue(CompressTool.extract_tar_gz(tar_path, tmp))
            self.assertFalse(os.path.exists(os.path.join(tmp, "evil.txt")))
            self.assertTrue(os.path.exists(os.path.join(tmp, "evil", "good.txt")))

    def test_tar_gz_blocks_absolute_path(self):
        """含绝对路径成员的归档不得写出解压目录。"""
        with tempfile.TemporaryDirectory() as tmp:
            abs_target = os.path.abspath(os.path.join(tmp, "..", "abs_evil.txt"))
            tar_path = os.path.join(tmp, "abs.tar.gz")
            with tarfile.open(tar_path, "w:gz") as tar:
                self._add_file(tar, abs_target, b"pwned")
            self.assertTrue(CompressTool.extract_tar_gz(tar_path, tmp))
            self.assertFalse(os.path.exists(abs_target))

    def test_tar_gz_skips_symlink_member(self):
        """符号链接成员应被跳过，避免链接型路径穿越。"""
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "sym.tar.gz")
            with tarfile.open(tar_path, "w:gz") as tar:
                info = tarfile.TarInfo("link_to_evil")
                info.type = tarfile.SYMTYPE
                info.linkname = "../evil.txt"
                tar.addfile(info)
            self.assertTrue(CompressTool.extract_tar_gz(tar_path, tmp))
            self.assertFalse(os.path.lexists(os.path.join(tmp, "sym", "link_to_evil")))

    def test_tar_gz_skips_hardlink_member(self):
        """硬链接成员应被跳过。"""
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "lnk.tar.gz")
            with tarfile.open(tar_path, "w:gz") as tar:
                self._add_file(tar, "real.txt", b"data")
                info = tarfile.TarInfo("hard_link")
                info.type = tarfile.LNKTYPE
                info.linkname = "real.txt"
                tar.addfile(info)
            self.assertTrue(CompressTool.extract_tar_gz(tar_path, tmp))
            self.assertTrue(os.path.exists(os.path.join(tmp, "lnk", "real.txt")))
            self.assertFalse(os.path.lexists(os.path.join(tmp, "lnk", "hard_link")))

    def test_tar_gz_skips_device_member(self):
        """设备类型成员应被跳过。"""
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "dev.tar.gz")
            with tarfile.open(tar_path, "w:gz") as tar:
                info = tarfile.TarInfo("dev_node")
                info.type = tarfile.CHRTYPE
                info.devmajor = 1
                info.devminor = 3
                tar.addfile(info)
            self.assertTrue(CompressTool.extract_tar_gz(tar_path, tmp))
            self.assertFalse(os.path.lexists(os.path.join(tmp, "dev", "dev_node")))

    def test_tar_gz_sanitizes_invalid_chars(self):
        """文件名中的 <> 会被替换为下划线。"""
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "char.tar.gz")
            with tarfile.open(tar_path, "w:gz") as tar:
                self._add_file(tar, "a<b>.txt", b"data")
            self.assertTrue(CompressTool.extract_tar_gz(tar_path, tmp))
            self.assertTrue(os.path.exists(os.path.join(tmp, "char", "a_b_.txt")))

    def test_tar_gz_skips_fifo_member(self):
        """FIFO 成员（isdev 已覆盖）应被跳过，不落盘也不触发 data filter 异常。"""
        with tempfile.TemporaryDirectory() as tmp:
            tar_path = os.path.join(tmp, "fifo.tar.gz")
            with tarfile.open(tar_path, "w:gz") as tar:
                info = tarfile.TarInfo("fifo_node")
                info.type = tarfile.FIFOTYPE
                tar.addfile(info)
            self.assertTrue(CompressTool.extract_tar_gz(tar_path, tmp))
            self.assertFalse(os.path.lexists(os.path.join(tmp, "fifo", "fifo_node")))

    def test_zip_blocks_parent_traversal(self):
        """zip 中的 ../ 成员应被跳过，不写到解压目录之外，也不被标准库净化后落盘。"""
        with tempfile.TemporaryDirectory() as tmp:
            zip_path = os.path.join(tmp, "evil.zip")
            with zipfile.ZipFile(zip_path, "w") as z:
                z.writestr("../evil.txt", b"pwned")
                z.writestr("good.txt", b"ok")
            CompressTool.extract_zip_recursive(zip_path, tmp)
            self.assertFalse(os.path.exists(os.path.join(tmp, "evil.txt")))
            self.assertFalse(os.path.exists(os.path.join(tmp, "evil", "evil.txt")))
            self.assertTrue(os.path.exists(os.path.join(tmp, "evil", "good.txt")))

    @staticmethod
    def _add_file(tar, name, data):
        info = tarfile.TarInfo(name)
        info.size = len(data)
        tar.addfile(info, io.BytesIO(data))


class TestIsWithinDirectory(unittest.TestCase):
    def test_inside_directory(self):
        base = os.path.abspath(os.path.join("root", "base"))
        self.assertTrue(CompressTool._is_within_directory(base, os.path.join(base, "a", "b.txt")))

    def test_same_directory(self):
        base = os.path.abspath(os.path.join("root", "base"))
        self.assertTrue(CompressTool._is_within_directory(base, base))

    def test_parent_traversal(self):
        base = os.path.abspath(os.path.join("root", "base"))
        self.assertFalse(CompressTool._is_within_directory(base, os.path.join(base, "..", "evil.txt")))

    def test_prefix_confusion(self):
        """同前缀但不同目录（base 与 base_evil）不应被误判为目录内。"""
        base = os.path.abspath(os.path.join("root", "base"))
        self.assertFalse(CompressTool._is_within_directory(base, base + "_evil" + os.sep + "x"))


if __name__ == "__main__":
    unittest.main()
