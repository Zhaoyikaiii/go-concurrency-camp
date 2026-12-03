//go:build !darwin && !windows

package ide

func zedLauncherCandidates(name string) []string { return []string{name} }
