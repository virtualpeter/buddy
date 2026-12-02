# Script examples

These `.buddy` files are [Starlark](https://github.com/google/starlark-go) scripts run with:

```sh
./path/to/script.buddy [-- arguments passed to the script]
buddy path/to/script.buddy [-- arguments passed to the script]
```

User scripts start with `#!/usr/bin/env buddy` and are executable. They use **`.buddy`**.

Arguments after `--` appear in the global `args` list inside the script.

## Included examples

| File | Purpose |
|------|---------|
| [bump-release.buddy](bump-release.buddy) | Illustrative workflow: resolve a policy by trigger, then update package install params (adjust IDs and names to your Jamf instance). |
| [script-sync.buddy](script-sync.buddy) | Sync a directory of script files with Jamf (`status`, `down`, `up`). Match is the download filename. |
| [mdm-renew.buddy](mdm-renew.buddy) | List computers whose MDM certificate expires by a date (`general.mdmCertificateExpiration` on `buddy computer get`). OldCA and Soon are the two renewal flags. Optionally renew those UDIDs in one call. |
| [demochange.buddy](demochange.buddy) | Easiest change-batch starter: edit the SETUP constants, then `plan_change` / optional `run_change`. Howto: [docs/change-batches.md](../docs/change-batches.md). |
| [app-desired.buddy](app-desired.buddy) | Desired-state app config (`app_reconcile`); generate with `buddy app import`. Cookbook: [docs/apps](../docs/generated/human/apps.md). |
| [change-batch-santa.buddy](change-batch-santa.buddy) | Same change-record flow with Santa-shaped triggers/package patterns (tenant-specific). Howto: [docs/change-batches.md](../docs/change-batches.md). |
| [setup-app-classic.buddy](setup-app-classic.buddy) | Classic greenfield new-app batch (prefs + PPPC profiles, cache/install). Howto: [docs/change-batches.md](../docs/change-batches.md#new-app-setup-classic). |
| [classic-platform-route.buddy](classic-platform-route.buddy) | GET-only Classic-on-Platform routing smoke (platform auth pin; default Classic-via-gateway). |
| [mcp.json](mcp.json) | Example MCP host config (`command`: `/usr/local/bin/buddy`; or run `buddy mcp setup` — see [docs/mcp.md](../docs/mcp.md)). |

## Full documentation

- [Reference manual](../docs/reference-manual.md) — configuration, CLI, scripting, and links to the API endpoint catalog.
- Canonical **built-in function** list (always matches your installed binary): `buddy help builtins`
- Starlark language subset: `buddy help starlark`
