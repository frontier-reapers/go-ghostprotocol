![go-ghostprotocol — Shared Go library for EVE Frontier client detection, GhostProtocol CLI discovery, and telemetry](docs/assets/social-banner.png)

# go-ghostprotocol

Shared Go library for **EVE Frontier** game-client process detection, cross-platform **GhostProtocol** CLI discovery (`ghostprotocol` / `armyofone` / `swarm`), Windows console-window suppression, and CLI client telemetry across [`reapers-helper`](https://github.com/frontier-reapers/reapers-helper), [`ghost-reaper`](https://github.com/frontier-reapers/ghost-reaper), and ecosystem tools.

- **Module:** `github.com/frontier-reapers/go-ghostprotocol`
- **Repository:** https://github.com/frontier-reapers/go-ghostprotocol

## Packages

| Package | Purpose |
| :--- | :--- |
| `github.com/frontier-reapers/go-ghostprotocol` | CLI discovery (`ResolveCLI`, `ResolveCLIWithEnv`, `ResolveCLIFromClientExe`, `InferServer`), Wine/Lutris/Proton runtime inspection, and typed GhostProtocol CLI client (`Client`, `ListClients`, `Pair`, `Call`, `ListKnownSystems`, `GetSystemMap`, `GetMapInfo`, `GetShipSnapshot`, `ListKillReports`) |
| `github.com/frontier-reapers/go-ghostprotocol/procwatch` | Minimal-overhead running EVE Frontier client detection (`exefile.exe` / `EVE Frontier`) and executable path extraction across Windows, macOS, Linux, and Wine/Proton |
| `github.com/frontier-reapers/go-ghostprotocol/procutil` | Cross-platform `HideWindow(*exec.Cmd)` helper preventing console window flashes on Windows (`CREATE_NO_WINDOW`) |

## Quick Start

```go
package main

import (
	"context"
	"fmt"

	"github.com/frontier-reapers/go-ghostprotocol"
	"github.com/frontier-reapers/go-ghostprotocol/procwatch"
)

func main() {
	proc := procwatch.NewOSChecker()
	cli := ghostprotocol.ResolveCLIWithEnv("", "stillness", proc)
	if !cli.Exists {
		fmt.Printf("GhostProtocol CLI not found (expected near %s)\n", cli.Path)
		return
	}

	client := ghostprotocol.NewClient(cli, "my-app", "observe", nil)
	clients, err := client.ListClients(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Printf("Found %d running EVE Frontier client(s)\n", len(clients))
}
```

## Discovery Order (`ResolveCLIWithEnv`)

1. Explicit `--cli` / configuration path (when provided).
2. Environment variables `GHOSTPROTOCOL_CLI`, then `ARMYOFONE_CLI` (with server fallback from `EVE_FRONTIER_SERVER`, defaulting to `stillness`).
3. Running `exefile.exe` / `EVE Frontier` process inspected via `procwatch.ClientDetector`, resolving the sibling `ghostprotocol` / `armyofone` / `swarm` binary in the same `bin64/` directory (or macOS `Resources/bin64/`).
4. Platform-standard installation paths:
   - **Windows:** All mounted fixed local drives (`C:`–`Z:`) under `\CCP\EVE Frontier\<server>\bin64\` and `\Games\CCP\EVE Frontier\<server>\bin64\`.
   - **macOS:** `~/Library/Application Support/EVE Frontier/<server>/bin64/` and `/Applications/EVE Frontier.app/Contents/Resources/bin64/`.
   - **Linux / Wine / Proton / WSL:** Active Wine/Proton process prefix, Lutris game YAML configs, `~/Games/eve-frontier`, `~/.wine`, `/mnt/c/CCP/EVE Frontier/`, and `/c/CCP/EVE Frontier/`.
5. `PATH` lookup for `ghostprotocol`, `armyofone`, or `swarm`.

## Security & Supported Platforms

- **Security model:** Process inspection uses native OS APIs (`CreateToolhelp32Snapshot` on Windows, `/proc` on Linux, `ps` on macOS) without shell interpolation or credential storage. Treat all in-game strings returned by GhostProtocol strictly as untrusted data. See [SECURITY.md](SECURITY.md).
- **Supported platforms:** Windows (`amd64`), macOS (`amd64` / `arm64`), and Linux (`amd64`, including Wine / Lutris / Proton / WSL).

## Contributing & License

See [CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). Licensed under the **MIT License** ([LICENSE](LICENSE)).
