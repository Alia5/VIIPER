package singleproc_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func openHID(vendorID, productID uint16) (*os.File, error) {
	uevents, err := filepath.Glob("/sys/class/hidraw/*/device/uevent")
	if err != nil {
		return nil, err
	}

	hidID := fmt.Sprintf(":%08X:%08X\n", vendorID, productID)
	for _, uevent := range uevents {
		content, err := os.ReadFile(uevent)
		if err != nil {
			return nil, err
		}
		if !strings.Contains(string(content), hidID) {
			continue
		}
		return os.Open(filepath.Join("/dev", filepath.Base(filepath.Dir(filepath.Dir(uevent)))))
	}
	return nil, errors.New("HID device not found")
}
