//go:build windows

package agent

// Windows has no syscall.Statfs; storage monitoring is omitted for development builds.
