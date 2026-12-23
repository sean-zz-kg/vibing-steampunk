# VSP changes and installation

## Changes

### Dynamic SAP destinations

- One stdio process serves any number of named SAP connections from `destination.json`. Each connection has its own session and cache. Restart VSP after changing the file. Switching connections requires no restart.
- Call `SAP(action="destinations")` to list names, clients, languages, default status and read-only flags. This local operation needs no SAP login and returns no credentials.
- Pass the exact name as a top-level argument on each call, for example `SAP(action="info", destination="QAS")`. Unknown names and `params.destination` are rejected.
- Set `"default": true` on at most one entry. If omitted everywhere, every SAP operation requires a destination. Calls never inherit the previous selection.
- Permissions come from each entry's `args`. **A name such as QAS or PRD provides no protection by itself.** Use `--read-only` to block changes, execution and RFC calls. It also enforces transport read-only mode. `--transport-read-only` alone only restricts transports.
- For writable systems, `--enable-transports` enables transport management and `--allow-transportable-edits` permits edits requiring a transport. SAP authorizations still apply.

### Transport request creation fallback (4f36a4b)

If SAP Organizer returns HTTP 400 with both `ADT_TM_COMMON_EXCEPTION` and `User action is not supported`, VSP retries with `CreateCorrectionRequest`.

This fallback requires a workbench package with no explicit transport target or CTS project. Set `object_url` to supply an ADT object path. Otherwise, VSP uses the package URI. If SAP returns no valid request number, check SAP before retrying to avoid duplicates.

## Quick installation (Windows and Codex)

### 1. Install VSP

Use an existing `vsp-multi.exe` or build it from the repository root with Go 1.26 or later.

```powershell
go build -o vsp-multi.exe ./cmd/vsp
```

### 2. Configure SAP destinations

Create `destination.json` in your project root. Add one or more entries. Replace the example names, URLs and placeholders. Set `SAP_CLIENT` and `SAP_LANGUAGE` explicitly for each system using a three-digit client string and a two-letter language code.

Both fields are required for each destination. VSP preserves leading zeros in client numbers and refuses to start if either value is missing, blank or malformed. Neither field has a default. Keep this file out of version control because it contains credentials.

```json
{
  "DEV": {
    "default": true,
    "args": [
      "--enable-transports",
      "--allow-transportable-edits"
    ],
    "env": {
      "SAP_URL": "https://dev.example.com",
      "SAP_CLIENT": "<DEV_CLIENT>",
      "SAP_LANGUAGE": "<DEV_LANGUAGE>",
      "SAP_USER": "<DEV_USER>",
      "SAP_PASSWORD": "<DEV_PASSWORD>"
    }
  },
  "QAS": {
    "args": [
      "--read-only",
      "--transport-read-only"
    ],
    "env": {
      "SAP_URL": "https://qas.example.com",
      "SAP_CLIENT": "<QAS_CLIENT>",
      "SAP_LANGUAGE": "<QAS_LANGUAGE>",
      "SAP_USER": "<QAS_USER>",
      "SAP_PASSWORD": "<QAS_PASSWORD>"
    }
  }
}
```

### 3. Register the MCP server

Add this section to `.codex/config.toml`. Set `command` to the executable path and `cwd` to the directory containing `destination.json`.

```toml
[mcp_servers.vsp]
command = 'D:\Agents\MCP\vibing-steampunk\vsp-multi.exe'
args = ["--destinations", "destination.json"]
cwd = 'D:\ABAP CODEX'
```

### 4. Verify the connections

Restart Codex and call `SAP(action="destinations")`. Check the default and permissions before connecting. With the example above, `SAP(action="info")` selects DEV and `SAP(action="info", destination="QAS")` selects the read-only system. Substitute your own names.
