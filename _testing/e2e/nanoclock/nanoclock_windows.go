package nanoclock

import "golang.org/x/sys/windows"

func Now() int64 {
	var fileTime windows.Filetime
	windows.GetSystemTimePreciseAsFileTime(&fileTime)
	return fileTime.Nanoseconds()
}
