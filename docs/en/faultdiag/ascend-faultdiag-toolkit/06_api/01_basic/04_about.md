# about

## Command Function

Displays the version information of the diagnostic tool, which is commonly used during installation verification or problem locating.

## Command Format

| Command Format | Description |
|---------|------|
| `about` | Views information about the diagnostic tool. |
| `about ?` | Displays details. |

## Parameter Description

No parameters. `?` is a built-in help identifier used to view command usage.

## Output Description

The console returns the version information: `MindCluster ascend-faultdiag-toolkit version: <version_number>`.

## Examples

Non-interactive mode (command and output):

```bash
ascend-fd-tk about
        MindCluster ascend-faultdiag-toolkit version: v0.10
```

Interactive mode (command and output):

```bash
ascend-fd-tk
>>> about
        MindCluster ascend-faultdiag-toolkit version: v0.10
```
