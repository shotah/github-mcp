# github-mcp

<p align="center">
  <img src="assets/banner.svg" alt="github-mcp — issues, pulls, and checks" width="100%">
</p>

<p align="center">
  <a href="https://github.com/shotah/github-mcp/actions/workflows/ci.yml"><img src="https://github.com/shotah/github-mcp/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/shotah/github-mcp/actions/workflows/release.yml"><img src="https://github.com/shotah/github-mcp/actions/workflows/release.yml/badge.svg" alt="Release"></a>
  <a href="https://github.com/shotah/github-mcp/actions/workflows/ci.yml"><img src="https://github.com/shotah/github-mcp/raw/gh-pages/badges/coverage.svg" alt="Coverage"></a>
  <a href="https://pkg.go.dev/github.com/shotah/github-mcp"><img src="https://pkg.go.dev/badge/github.com/shotah/github-mcp.svg" alt="Go Reference"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/shotah/github-mcp" alt="Go version">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/shotah/github-mcp" alt="License"></a>
</p>

GitHub issues, pull requests, and checks over MCP stdio. Server id `github`. The host calls `github__issues_list`.

Needs `GITHUB_TOKEN` (or `GH_TOKEN`) in the process environment. Without one, the process still finishes the handshake, publishes no tools, and writes `GITHUB_TOKEN is not set` to stderr and to the server instructions. The other servers stay up. It is in the default george grant with `force = true`.

No local diff, stage, or commit. Those stay on `git` and `fs`. Naming: [george docs/mcp-naming.md](https://github.com/shotah/george/blob/main/docs/mcp-naming.md).

## Tools

| Tool | Host call |
| --- | --- |
| `issues_list` | `github__issues_list` |
| `issues_get` | `github__issues_get` |
| `issues_search` | `github__issues_search` |
| `issues_create` | `github__issues_create` |
| `pulls_list` | `github__pulls_list` |
| `pulls_get` | `github__pulls_get` |
| `pulls_create` | `github__pulls_create` |
| `checks_list` | `github__checks_list` |
| `account_get` | `github__account_get` |
| `contents_get` | `github__contents_get` |

`issues_list` omits pull requests. `contents_get` reads one remote file or one directory level. `pulls_create` does not push.

## Run

```bash
go install github.com/shotah/github-mcp@latest
GITHUB_TOKEN=… github-mcp
```

`--api-base` overrides `https://api.github.com`.

```toml
[[server]]
name    = "github"
command = "github-mcp"
force   = true
```

## Development

```bash
make lint
make test
make coverage   # fails below 70%
make release    # patch bump; BUMP=minor|major or TAG=v0.2.0
```

CI (`.github/workflows/ci.yml`) runs the same lint, tests, and `scripts/check-coverage.sh` at 70%. `make check` is the local equivalent. `make release` writes `VERSION`, tags `v*` and floating `latest`, and pushes so the Release workflow runs.
