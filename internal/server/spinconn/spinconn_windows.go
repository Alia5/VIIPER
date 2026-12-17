package spinconn

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const fionread = 0x4004667f

func pending(fd uintptr) uint32 {
	var available, returned uint32
	_ = windows.WSAIoctl(windows.Handle(fd), fionread, nil, 0, (*byte)(unsafe.Pointer(&available)), uint32(unsafe.Sizeof(available)), &returned, nil, 0)
	return available
}

func now() int64 {
	var fileTime windows.Filetime
	windows.GetSystemTimePreciseAsFileTime(&fileTime)
	return fileTime.Nanoseconds()
}
