package spinconn

import (
	"time"

	"golang.org/x/sys/unix"
)

func pending(fd uintptr) uint32 {
	available, _ := unix.IoctlGetInt(int(fd), unix.SIOCINQ)
	return uint32(available)
}

func now() int64 {
	return time.Now().UnixNano()
}
