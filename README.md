# kubectl-configctl

A kubectl plugin to manage multiple kubeconfig files — merge, split, and list contexts.

## Install

### From releases

Download the latest binary from [Releases](https://github.com/petersr/kubectl-configctl/releases) and place it in your `$PATH`.

### From source

```bash
go install github.com/petersr/kubectl-configctl@latest
```

### Verify

```bash
kubectl configctl version
```

## Usage

kubectl-configctl manages a directory of individual kubeconfig files (one per cluster/context) and can merge them into a single config or split a combined config into individual files.

**Config directory**: `~/.kube/configs/` by default. Override with `--dir` or `KUBECONFIG_DIR`.

### Merge configs

Merge all kubeconfig files from the config directory into a single file:

```bash
# Merge into ~/.kube/config (default)
kubectl configctl merge

# Merge into a specific file
kubectl configctl merge -o /path/to/output

# Skip backup
kubectl configctl merge -f
```

### Split contexts

Split contexts from a kubeconfig into individual files in the config directory:

```bash
# Split a specific context
kubectl configctl split my-context

# Split multiple contexts
kubectl configctl split ctx-a ctx-b

# Split all contexts
kubectl configctl split --all

# Split from a specific source file
kubectl configctl split --all -s /path/to/kubeconfig
```

### List files and contexts

```bash
# List kubeconfig files in the config directory
kubectl configctl list files

# List all contexts with their cluster and auth info
kubectl configctl list contexts
```

## Configuration

| Flag / Env | Description | Default |
|---|---|---|
| `--dir` / `KUBECONFIG_DIR` | Directory containing kubeconfig files | `~/.kube/configs` |
| `--output` / `KUBECONFIG` | Merge output path | `~/.kube/config` |

## How it works

kubectl-configctl uses `k8s.io/client-go/tools/clientcmd` for all kubeconfig operations — no shelling out to `kubectl`. This means it works without kubectl installed and handles edge cases (embedded certs, exec-based auth, etc.) correctly.

The workflow is:

1. Keep individual kubeconfig files in `~/.kube/configs/` (one per cluster)
2. Run `kubectl configctl merge` to combine them into `~/.kube/config`
3. Use `kubectl configctl split --all` to break a combined config back into individual files

## License

MIT
