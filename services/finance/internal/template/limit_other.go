//go:build !linux

package template

// limitMemory only works on Linux, where the service runs.
func limitMemory(int, uint64) {}
