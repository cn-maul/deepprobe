//go:build windows

package host

import (
	"fmt"
	"syscall"
	"unsafe"
)

func getUptime() (int64, error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getTickCount64 := kernel32.NewProc("GetTickCount64")
	ret, _, _ := getTickCount64.Call()
	return int64(ret), nil
}

func getPrivilegeLevel() string {
	return "user"
}

func getMachineID() (string, error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getVolumeInformation := kernel32.NewProc("GetVolumeInformationW")

	var volumeSerialNumber uint32

	path, _ := syscall.UTF16PtrFromString("C:\\")
	ret, _, _ := getVolumeInformation.Call(
		uintptr(unsafe.Pointer(path)),
		0,
		0,
		uintptr(unsafe.Pointer(&volumeSerialNumber)),
		0,
		0,
		0,
		0,
	)

	if ret == 0 {
		return "", fmt.Errorf("failed to get volume information")
	}

	return fmt.Sprintf("%d", volumeSerialNumber), nil
}
