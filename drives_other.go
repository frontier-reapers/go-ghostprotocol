//go:build !windows

package ghostprotocol

func localFixedDrives() []string {
	return []string{"C:"}
}
