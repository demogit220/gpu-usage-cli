# gpu-usage-cli

A lightweight command-line tool to monitor GPU utilization and VRAM usage in real-time. Perfect for tracking GPU activity during training, inference, or development workflows.

## Features

- **Real-time GPU monitoring** — Query GPU utilization and VRAM usage instantly
- **JSON output** — Machine-readable format for scripting and integration
- **Watch mode** — Continuous monitoring with configurable intervals
- **GPU filtering** — Isolate a specific GPU by index
- **Error handling** — Graceful fallback when `nvidia-smi` is unavailable
- **Cross-platform ready** — Designed for Linux, macOS, and Windows (GPU support depends on `nvidia-smi`)

## Requirements

- **nvidia-smi** — NVIDIA GPU drivers must be installed and `nvidia-smi` must be in your PATH

Check if you have it:
```bash
nvidia-smi
```

## Installation

### Option 1: Build from source

```bash
git clone https://github.com/demogit220/gpu-usage-cli.git
cd gpu-usage-cli
go build -o gpu-usage-cli
```

Optionally, move the binary to your PATH:
```bash
sudo mv gpu-usage-cli /usr/local/bin/
```

### Option 2: Go install (if released)

```bash
go install github.com/demogit220/gpu-usage-cli@latest
```

## Usage

### Single query

```bash
./gpu-usage-cli usage
```

Output:
```
GPU 0: Utilization: 45% | VRAM Used: 2048 MB
GPU 1: Utilization: 0% | VRAM Used: 512 MB
```

### JSON output

```bash
./gpu-usage-cli usage --json
```

Output:
```json
[
  {
    "index": 0,
    "util": 45,
    "mem_mb": 2048
  },
  {
    "index": 1,
    "util": 0,
    "mem_mb": 512
  }
]
```

### Watch mode (5 samples every 2 seconds)

```bash
./gpu-usage-cli usage --watch 2s --count 5
```

### Infinite watch (Ctrl+C to stop)

```bash
./gpu-usage-cli usage --watch 2s --count 0
```

### Filter by GPU index

```bash
./gpu-usage-cli usage --gpu 1
```

Shows only GPU 1.

### Combine flags

```bash
./gpu-usage-cli usage --watch 1s --count 10 --gpu 0 --json
```

Watch GPU 0 in JSON format for 10 samples with 1-second intervals.

## Flags

| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--json` | `-j` | bool | `false` | Output as JSON |
| `--watch` | `-w` | duration | `0` | Watch interval (e.g., `2s`, `500ms`). Set to enable repeated sampling |
| `--count` | `-c` | int | `1` | Number of samples to take when watching. Use `0` for infinite |
| `--gpu` | `-g` | int | `-1` | GPU index to show. Use `-1` to show all GPUs |

## Examples

**Monitor GPU 0 for 30 seconds at 1-second intervals:**
```bash
./gpu-usage-cli usage --gpu 0 --watch 1s --count 30
```

**Export GPU stats to a JSON file every 5 seconds (infinite):**
```bash
./gpu-usage-cli usage --json --watch 5s --count 0 > gpu_stats.jsonl &
```

**Quick single-line check:**
```bash
./gpu-usage-cli usage
```

## Architecture

- **`cmd/`** — Cobra CLI commands (`root.go`, `usage.go`)
- **`internal/`** — Parsing logic and types (`parse.go`, `parse_test.go`)
- **`main.go`** — Entry point
- **`.github/workflows/ci.yml`** — Automated testing (GitHub Actions)

### Parser

The `internal.ParseNvidiaSMIOutput` function parses CSV output from:
```
nvidia-smi --query-gpu=utilization.gpu,memory.used --format=csv,noheader,nounits
```

It handles multiple GPUs (one line per GPU) and returns structured `GPUStat` objects.

## Testing

Run unit tests:
```bash
go test ./... -v
```

Example test output:
```
=== RUN   TestParseNvidiaSMIOutput_Multiple
--- PASS: TestParseNvidiaSMIOutput_Multiple (0.00s)
=== RUN   TestParseNvidiaSMIOutput_Malformed
--- PASS: TestParseNvidiaSMIOutput_Malformed (0.00s)
PASS
ok      github.com/demogit220/gpu-usage-cli/internal    0.002s
```

## Development

### Build and test locally

```bash
go build -o gpu-usage-cli
go test ./...
go vet ./...
```

### Code standards

- Format: `go fmt ./...`
- Linting: `golangci-lint run ./...` (optional)

## Troubleshooting

### `nvidia-smi not found`

Ensure NVIDIA drivers are installed:
```bash
# Ubuntu/Debian
sudo apt-get install nvidia-utils

# macOS (via Homebrew)
brew install cuda

# Windows
# Download from https://www.nvidia.com/Download/driverDetails.aspx
```

### Watch mode doesn't update

Ensure the `--watch` interval is greater than 0. Default `--count` is 1 (single sample):
```bash
# Correct: watch mode
./gpu-usage-cli usage --watch 2s

# Incorrect: single sample (watch is ignored)
./gpu-usage-cli usage
```

### Permission denied

If you get permission errors when moving the binary to `/usr/local/bin/`:
```bash
chmod +x gpu-usage-cli
sudo mv gpu-usage-cli /usr/local/bin/
```

## Contributing

We welcome issues, bug reports, and pull requests. Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

MIT License. See [LICENSE](LICENSE) for details.
