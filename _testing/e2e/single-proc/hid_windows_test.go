package singleproc_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var hidDGetHidGuid = windows.NewLazySystemDLL("hid.dll").NewProc("HidD_GetHidGuid")

func openHID(vendorID, productID uint16) (*os.File, error) {
	var hidGUID windows.GUID
	hidDGetHidGuid.Call(uintptr(unsafe.Pointer(&hidGUID)))
	paths, err := windows.CM_Get_Device_Interface_List("", &hidGUID, windows.CM_GET_DEVICE_INTERFACE_LIST_PRESENT)
	if err != nil {
		return nil, err
	}

	hardwareID := fmt.Sprintf("vid_%04x&pid_%04x", vendorID, productID)
	for _, path := range paths {
		if !strings.Contains(strings.ToLower(path), hardwareID) {
			continue
		}
		name, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return nil, err
		}
		handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
		if err != nil {
			return nil, err
		}
		return os.NewFile(uintptr(handle), path), nil
	}
	return nil, errors.New("HID device not found")
}
