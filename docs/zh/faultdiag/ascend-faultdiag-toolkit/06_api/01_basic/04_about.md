# about

## 命令功能

查看诊断工具的版本信息，常用于安装验证或问题定位。

## 命令格式

| 命令格式 | 描述 |
|---------|------|
| `about` | 查看关于诊断工具的信息 |
| `about ?` | 查看详情 |

## 参数说明

无业务参数，`?` 为内置帮助标识，用于查看命令用法。

## 输出说明

控制台返回版本信息

## 示例

**非交互式命令执行**

```bash
ascend-fd-tk about
```

**交互式命令执行**

```bash
ascend-fd-tk
about
```

回显示例如下：

```output
MindCluster ascend-faultdiag-toolkit诊断工具版本：{version}
```
