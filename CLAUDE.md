# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Test Commands

```bash
go build -o kubectl-configctl .                # Build binary
go build -ldflags "-s -w" -o kubectl-configctl . # Build stripped
go vet ./...                                   # Static analysis
go test -race ./...                            # Run tests with race detector
golangci-lint run ./...                        # Lint
```

**After any significant change, run the full CI pipeline locally before considering the work done:**
```bash
make ci
```

Cross-compile (all targets use CGO_ENABLED=0):
```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o kubectl-configctl-linux-arm64 .
```

Version injection at build time:
```bash
go build -ldflags "-s -w -X main.version=v1.0.0" -o kubectl-configctl .
```

## Architecture

**CLI framework**: `alecthomas/kong` with struct-based command definitions in `cmd/`. Commands: `merge`, `split`, `list`, `version`.

**Kubeconfig operations** (`internal/kubeconfig/`): Pure Go kubeconfig handling via `k8s.io/client-go/tools/clientcmd`. No shelling out to kubectl.

- `LoadAndMerge(paths)` — loads multiple kubeconfig files and merges them using clientcmd loading rules
- `Split(config, contextName)` — extracts a single context with its cluster and auth info
- `Write(config, path)` — writes kubeconfig to file
- `Backup(path)` — creates `.bak` copy before overwriting
- `ListFiles(dir)` — finds kubeconfig files (`.yaml`, `.yml`, `.json`, no extension) in a directory

**Global flags**: `--dir` / `-d` / `KUBECONFIG_DIR` sets the config directory (default: `~/.kube/configs`).

**Plugin convention**: Binary is named `kubectl-configctl`. When placed in `$PATH`, kubectl discovers it as `kubectl configctl`.

## Release

GoReleaser on tag push (`v*`). Produces 6 binaries: linux/darwin/windows x amd64/arm64. All statically linked, no CGO.
