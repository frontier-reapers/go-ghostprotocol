// Package ghostprotocol locates and communicates with the EVE Frontier
// GhostProtocol CLI (ghostprotocol / armyofone / swarm) across Windows,
// macOS, WSL, and Linux Wine/Lutris/Proton installations.
package ghostprotocol

import (
	"os"
	"os/exec"
	"path"
	"runtime"
	"strings"

	"github.com/frontier-reapers/go-ghostprotocol/procwatch"
)

// WineRuntime holds the Wine/Proton binary and environment settings needed to
// invoke a Windows GhostProtocol CLI inside a Linux Wine/Lutris/Proton prefix.
type WineRuntime struct {
	WineBin    string   `json:"wineBin,omitempty"`
	WinePrefix string   `json:"winePrefix,omitempty"`
	ExtraEnv   []string `json:"-"`
}

// ResolvedCLI describes the located GhostProtocol CLI binary, server, and Wine metadata.
type ResolvedCLI struct {
	Path            string `json:"path"`
	Server          string `json:"server"`
	RequestedServer string `json:"requestedServer,omitempty"`
	Exists          bool   `json:"exists"`
	Explicit        bool   `json:"explicit"`
	UseWine         bool   `json:"useWine"`
	WinePrefix      string `json:"winePrefix,omitempty"`
	WineBin         string `json:"wineBin,omitempty"`
}

// InferServer extracts the EVE Frontier server name (e.g. "stillness" or "liminality")
// from a CLI or client executable path, falling back to fallback (or "stillness").
func InferServer(cliPath, fallback string) string {
	fb := strings.ToLower(strings.TrimSpace(fallback))
	if fb == "" {
		fb = "stillness"
	}
	cleaned := strings.TrimSpace(cliPath)
	if cleaned == "" {
		return fb
	}
	parts := strings.Split(strings.ReplaceAll(strings.ToLower(cleaned), `\`, "/"), "/")
	for i, seg := range parts {
		if seg == "eve frontier" && i+1 < len(parts) && parts[i+1] != "" && parts[i+1] != "bin64" {
			return parts[i+1]
		}
	}
	for _, seg := range parts {
		if seg == "stillness" || seg == "liminality" {
			return seg
		}
	}
	return fb
}

// ResolveCLI locates ghostprotocol/armyofone/swarm across Windows, macOS, and Linux (Wine/Lutris/Proton/WSL).
func ResolveCLI(explicitPath, server string) ResolvedCLI {
	home, _ := os.UserHomeDir()
	exists := defaultExists
	extraPrefixes := discoverLinuxWinePrefixes(home)
	cli := resolveCLIWithPrefixesAndDrives(runtime.GOOS, explicitPath, server, home, os.Getenv("WINEPREFIX"), extraPrefixes, localFixedDrives(), exists, exec.LookPath)
	return populateWineBin(cli, exists)
}

// ResolveCLIWithEnv resolves the GhostProtocol CLI using explicitPath, environment
// overrides (GHOSTPROTOCOL_CLI, ARMYOFONE_CLI, EVE_FRONTIER_SERVER), an optional
// running game client detector (procwatch.ClientDetector), and standard OS discovery.
func ResolveCLIWithEnv(explicitPath, server string, proc procwatch.Checker) ResolvedCLI {
	home, _ := os.UserHomeDir()
	extraPrefixes := discoverLinuxWinePrefixes(home)
	cli := resolveCLIWithEnvAndProbes(
		runtime.GOOS,
		explicitPath,
		server,
		home,
		os.Getenv,
		extraPrefixes,
		localFixedDrives(),
		defaultExists,
		exec.LookPath,
		proc,
	)
	return populateWineBin(cli, defaultExists)
}

func resolveCLIWithEnvAndProbes(
	goos, explicitPath, server, home string,
	getenv func(string) string,
	extraPrefixes, drives []string,
	exists func(string) bool,
	lookPath func(string) (string, error),
	proc procwatch.Checker,
) ResolvedCLI {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	requested := strings.ToLower(strings.TrimSpace(server))
	if requested == "" {
		requested = strings.ToLower(strings.TrimSpace(getenv("EVE_FRONTIER_SERVER")))
	}
	if requested == "" {
		requested = "stillness"
	}

	if ep := strings.TrimSpace(explicitPath); ep != "" {
		cli := resolveCLIWithPrefixesAndDrives(goos, ep, requested, home, getenv("WINEPREFIX"), extraPrefixes, drives, exists, lookPath)
		cli.RequestedServer = requested
		return cli
	}

	for _, envKey := range []string{"GHOSTPROTOCOL_CLI", "ARMYOFONE_CLI"} {
		if env := strings.TrimSpace(getenv(envKey)); env != "" {
			useWine := needsWine(goos, env)
			wp := ""
			if useWine {
				wp = inferWinePrefix(env)
				if wp == "" {
					wp = strings.TrimSpace(getenv("WINEPREFIX"))
				}
			}
			return ResolvedCLI{
				Path:            env,
				Server:          InferServer(env, requested),
				RequestedServer: requested,
				Exists:          exists(env),
				Explicit:        true,
				UseWine:         useWine,
				WinePrefix:      wp,
			}
		}
	}

	if proc != nil {
		if det, ok := proc.(procwatch.ClientDetector); ok {
			if running, exePath := det.DetectClient(); running && exePath != "" {
				if sibling, found := ResolveCLIFromClientExeWith(goos, exePath, requested, exists); found {
					sibling.RequestedServer = requested
					return sibling
				}
			}
		}
	}

	cli := resolveCLIWithPrefixesAndDrives(goos, "", requested, home, getenv("WINEPREFIX"), extraPrefixes, drives, exists, lookPath)
	cli.RequestedServer = requested
	return cli
}

func defaultExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func populateWineBin(cli ResolvedCLI, exists func(string) bool) ResolvedCLI {
	if !cli.UseWine {
		return cli
	}
	if envWine := strings.TrimSpace(os.Getenv("GHOSTPROTOCOL_WINE")); envWine != "" {
		cli.WineBin = envWine
	} else if envWine := strings.TrimSpace(os.Getenv("REAPERS_HELPER_WINE")); envWine != "" {
		cli.WineBin = envWine
	} else if rt := DetectRunningWineRuntime(cli.WinePrefix); rt.WineBin != "" {
		cli.WineBin = rt.WineBin
	} else if proton := strings.TrimSpace(os.Getenv("PROTONPATH")); proton != "" {
		cand := path.Join(proton, "files", "bin", "wine")
		if exists(cand) {
			cli.WineBin = cand
		}
	}
	return cli
}

// ResolveCLIWith resolves the CLI using injected platform probes (for deterministic tests).
func ResolveCLIWith(
	goos, explicitPath, server, home, winePrefix string,
	exists func(string) bool,
	lookPath func(string) (string, error),
) ResolvedCLI {
	return resolveCLIWithPrefixesAndDrives(goos, explicitPath, server, home, winePrefix, nil, []string{"C:"}, exists, lookPath)
}

// ResolveCLIWithDrives resolves the CLI using injected platform probes and Windows fixed drive letters.
func ResolveCLIWithDrives(
	goos, explicitPath, server, home, winePrefix string,
	drives []string,
	exists func(string) bool,
	lookPath func(string) (string, error),
) ResolvedCLI {
	return resolveCLIWithPrefixesAndDrives(goos, explicitPath, server, home, winePrefix, nil, drives, exists, lookPath)
}

func resolveCLIWithPrefixesAndDrives(
	goos, explicitPath, server, home, winePrefix string,
	extraPrefixes []string,
	drives []string,
	exists func(string) bool,
	lookPath func(string) (string, error),
) ResolvedCLI {
	srv := strings.ToLower(strings.TrimSpace(server))
	if srv == "" {
		srv = "stillness"
	}
	if ep := strings.TrimSpace(explicitPath); ep != "" {
		useWine := needsWine(goos, ep)
		wp := ""
		if useWine {
			wp = inferWinePrefix(ep)
			if wp == "" {
				wp = strings.TrimSpace(winePrefix)
			}
		}
		return ResolvedCLI{
			Path:            ep,
			Server:          InferServer(ep, srv),
			RequestedServer: srv,
			Exists:          exists(ep),
			Explicit:        true,
			UseWine:         useWine,
			WinePrefix:      wp,
		}
	}

	servers := []string{srv}
	if srv == "stillness" {
		servers = append(servers, "liminality")
	} else if srv == "liminality" {
		servers = append(servers, "stillness")
	} else {
		servers = append(servers, "stillness", "liminality")
	}

	type candidate struct {
		path       string
		server     string
		winePrefix string
	}
	var candidates []candidate
	switch goos {
	case "windows":
		normDrives := normalizeDrives(drives)
		for _, rootRel := range []string{`CCP\EVE Frontier`, `Games\CCP\EVE Frontier`} {
			for _, d := range normDrives {
				for _, s := range servers {
					for _, bin := range []string{"ghostprotocol.exe", "armyofone.exe", "swarm.exe"} {
						candidates = append(candidates, candidate{path: d + `\` + rootRel + `\` + s + `\bin64\` + bin, server: s})
					}
				}
			}
		}
	case "darwin":
		for _, s := range servers {
			for _, bin := range []string{"ghostprotocol", "armyofone", "swarm"} {
				candidates = append(candidates, candidate{path: path.Join(home, "Library", "Application Support", "EVE Frontier", s, "bin64", bin), server: s})
			}
		}
		for _, bin := range []string{"ghostprotocol", "armyofone", "swarm"} {
			candidates = append(candidates, candidate{path: "/Applications/EVE Frontier.app/Contents/Resources/bin64/" + bin, server: srv})
		}
	default:
		var prefixes []string
		seenPrefix := make(map[string]bool)
		addPrefix := func(p string) {
			p = strings.TrimSpace(p)
			if p == "" {
				return
			}
			p = path.Clean(p)
			if seenPrefix[p] {
				return
			}
			seenPrefix[p] = true
			prefixes = append(prefixes, p)
		}
		addPrefix(winePrefix)
		for _, p := range extraPrefixes {
			addPrefix(p)
		}
		if home != "" {
			addPrefix(path.Join(home, "Games", "eve-frontier"))
			addPrefix(path.Join(home, ".wine"))
		}
		for _, wp := range prefixes {
			for _, s := range servers {
				for _, bin := range []string{"ghostprotocol.exe", "armyofone.exe", "swarm.exe"} {
					candidates = append(candidates, candidate{
						path:       path.Join(wp, "drive_c", "CCP", "EVE Frontier", s, "bin64", bin),
						server:     s,
						winePrefix: wp,
					})
				}
			}
		}
		for _, s := range servers {
			for _, bin := range []string{"ghostprotocol.exe", "armyofone.exe", "swarm.exe"} {
				candidates = append(candidates,
					candidate{path: "/mnt/c/CCP/EVE Frontier/" + s + "/bin64/" + bin, server: s},
					candidate{path: "/c/CCP/EVE Frontier/" + s + "/bin64/" + bin, server: s},
				)
			}
		}
	}

	for _, cand := range candidates {
		if exists(cand.path) {
			useWine := needsWine(goos, cand.path)
			wp := cand.winePrefix
			if useWine && wp == "" {
				wp = inferWinePrefix(cand.path)
			}
			return ResolvedCLI{
				Path:            cand.path,
				Server:          cand.server,
				RequestedServer: srv,
				Exists:          true,
				UseWine:         useWine,
				WinePrefix:      wp,
			}
		}
	}
	if lookPath != nil {
		for _, bin := range []string{"ghostprotocol", "armyofone", "swarm"} {
			if p, err := lookPath(bin); err == nil && strings.TrimSpace(p) != "" {
				useWine := needsWine(goos, p)
				wp := ""
				if useWine {
					wp = inferWinePrefix(p)
				}
				return ResolvedCLI{
					Path:            p,
					Server:          InferServer(p, srv),
					RequestedServer: srv,
					Exists:          true,
					UseWine:         useWine,
					WinePrefix:      wp,
				}
			}
		}
	}
	fallback := "ghostprotocol"
	fallbackPrefix := ""
	if len(candidates) > 0 {
		fallback = candidates[0].path
		fallbackPrefix = candidates[0].winePrefix
	}
	useWine := needsWine(goos, fallback)
	return ResolvedCLI{
		Path:            fallback,
		Server:          srv,
		RequestedServer: srv,
		Exists:          false,
		UseWine:         useWine,
		WinePrefix:      fallbackPrefix,
	}
}

func inferWinePrefix(cliPath string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(cliPath), `\`, "/")
	lower := strings.ToLower(normalized)
	idx := strings.Index(lower, "/drive_c/")
	if idx <= 0 {
		return ""
	}
	return path.Clean(normalized[:idx])
}

// ResolveCLIFromClientExe locates a sibling GhostProtocol CLI next to a running
// EVE Frontier client executable (e.g. exefile.exe in bin64/).
func ResolveCLIFromClientExe(clientExePath, server string) (ResolvedCLI, bool) {
	cli, ok := ResolveCLIFromClientExeWith(runtime.GOOS, clientExePath, server, defaultExists)
	if !ok {
		return ResolvedCLI{}, false
	}
	return populateWineBin(cli, defaultExists), true
}

// ResolveCLIFromClientExeWith resolves a sibling GhostProtocol CLI next to clientExePath
// using an injected file existence probe.
func ResolveCLIFromClientExeWith(goos, clientExePath, server string, exists func(string) bool) (ResolvedCLI, bool) {
	trimmed := strings.TrimSpace(clientExePath)
	if trimmed == "" || exists == nil {
		return ResolvedCLI{}, false
	}
	srv := strings.ToLower(strings.TrimSpace(server))
	if srv == "" {
		srv = "stillness"
	}

	dir, sep := splitDirAndSep(trimmed)
	if dir == "" {
		return ResolvedCLI{}, false
	}

	bins := []string{"ghostprotocol", "armyofone", "swarm"}
	if goos == "windows" || strings.HasSuffix(strings.ToLower(trimmed), ".exe") {
		bins = []string{"ghostprotocol.exe", "armyofone.exe", "swarm.exe"}
	}

	var candidates []string
	for _, bin := range bins {
		candidates = append(candidates, joinWithSep(dir, bin, sep))
	}
	if goos == "darwin" && strings.HasSuffix(strings.ToLower(dir), "/contents/macos") {
		resBin64 := path.Join(path.Dir(dir), "Resources", "bin64")
		for _, bin := range []string{"ghostprotocol", "armyofone", "swarm"} {
			candidates = append(candidates, path.Join(resBin64, bin))
		}
	}

	for _, cand := range candidates {
		if exists(cand) {
			useWine := needsWine(goos, cand)
			wp := ""
			if useWine {
				wp = inferWinePrefix(cand)
			}
			return ResolvedCLI{
				Path:            cand,
				Server:          InferServer(cand, srv),
				RequestedServer: srv,
				Exists:          true,
				Explicit:        false,
				UseWine:         useWine,
				WinePrefix:      wp,
			}, true
		}
	}
	return ResolvedCLI{}, false
}

func normalizeDrives(drives []string) []string {
	if len(drives) == 0 {
		return []string{"C:"}
	}
	seen := make(map[string]bool, len(drives))
	out := make([]string, 0, len(drives))
	for _, d := range drives {
		cleaned := strings.TrimRight(strings.TrimSpace(d), `\/`)
		if len(cleaned) == 1 && ((cleaned[0] >= 'a' && cleaned[0] <= 'z') || (cleaned[0] >= 'A' && cleaned[0] <= 'Z')) {
			cleaned += ":"
		}
		if len(cleaned) != 2 || cleaned[1] != ':' {
			continue
		}
		upper := strings.ToUpper(cleaned)
		if seen[upper] {
			continue
		}
		seen[upper] = true
		out = append(out, upper)
	}
	if len(out) == 0 {
		return []string{"C:"}
	}
	return out
}

func splitDirAndSep(p string) (string, string) {
	if strings.Contains(p, `\`) {
		idx := strings.LastIndexByte(p, '\\')
		if idx <= 0 {
			return "", `\`
		}
		return p[:idx], `\`
	}
	idx := strings.LastIndexByte(p, '/')
	if idx < 0 {
		return "", "/"
	}
	if idx == 0 {
		return "/", "/"
	}
	return p[:idx], "/"
}

func joinWithSep(dir, elem, sep string) string {
	if dir == "/" {
		return "/" + elem
	}
	return strings.TrimRight(dir, sep) + sep + elem
}

func needsWine(goos, filePath string) bool {
	if goos != "linux" {
		return false
	}
	lower := strings.ToLower(filePath)
	return strings.HasSuffix(lower, ".exe") && !strings.HasPrefix(lower, "/mnt/") && !strings.HasPrefix(lower, "/c/")
}
