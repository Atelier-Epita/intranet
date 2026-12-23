package template

import "golang.org/x/sys/unix"

// limitMemory bounds the private memory of a process; a failure leaves the limit of the container.
func limitMemory(pid int, limit uint64) {
	_ = unix.Prlimit(pid, unix.RLIMIT_DATA, &unix.Rlimit{Cur: limit, Max: limit}, nil)
}
