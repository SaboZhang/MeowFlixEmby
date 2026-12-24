//go:build !windows

package daemon

func platformPlayerCandidates() map[string][]string { return nil }
