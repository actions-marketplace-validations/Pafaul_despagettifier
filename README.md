# despagettifier

Static analysis that reports per-function cyclomatic-style metrics using Tree-sitter.

**Supported languages**

- Go (`.go`)
- JavaScript (`.js`)
- Rust (`.rs`)
- and more to come

## Build and test (local)

```bash
make test    # CGO-enabled; requires a C toolchain (e.g. Xcode CLI tools on macOS, build-essential on Linux)
make build   # writes bin/despagettifier
```

## Docker image

On each `v*` git tag, CI pushes an image to GitHub Container Registry:

`ghcr.io/<owner>/despagettifier:<tag>`

(e.g. after tag `v1.0.0`, pull `ghcr.io/<owner>/despagettifier:v1.0.0`).

## GitHub Action

Use a [version tag](https://github.com/<owner>/despagettifier/releases) of this repository:

```yaml
- uses: <owner>/despagettifier@v1
  with:
    paths: "*.go"
    sort: complexity
```

**Inputs**

| Input   | Required | Description |
|---------|----------|-------------|
| `paths` | yes      | Space- or newline-separated files or glob patterns (see tool help for glob limits). |
| `sort`  | no       | `complexity`, `line`, `name`, or empty for default ordering. |

The job must checkout the code you want to analyze; the container runs with the workspace mounted at the job’s working directory.
