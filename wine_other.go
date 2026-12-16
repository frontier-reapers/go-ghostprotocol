//go:build !linux

package ghostprotocol

func discoverLinuxWinePrefixes(_ string) []string {
	return nil
}

// DetectRunningWineRuntime returns an empty WineRuntime on non-Linux hosts.
func DetectRunningWineRuntime(_ string) WineRuntime {
	return WineRuntime{}
}

// SamePrefix reports whether two non-empty Wine prefix strings are equal.
func SamePrefix(a, b string) bool {
	return a != "" && a == b
}
