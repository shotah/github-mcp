# Agent notes

Naming contract: [george docs/mcp-naming.md](https://github.com/shotah/george/blob/main/docs/mcp-naming.md).

| Layer | Value |
| --- | --- |
| Server id | `github` |
| Tools | `issues_list`, `issues_get`, `issues_search`, `issues_create`, `pulls_list`, `pulls_get`, `pulls_create`, `checks_list`, `account_get`, `contents_get` |
| Host-facing | `github__issues_list`, … |

Do not put `github` on a tool name. Do not register `file_*` or `diff_*`. Remote file bodies are `contents_get`. Showing a diff is `git__diff_get`. Applying one is `fs__file_patch`.

Do not `git init` here.
