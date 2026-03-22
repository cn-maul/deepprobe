//go:build windows

package os

import (
	"fmt"
	"syscall"
	"unsafe"
)

func init() {
}

func getDistribution() string {
	return "Windows"
}

func getVersion() string {
	ntdll := syscall.NewLazyDLL("ntdll.dll")
	rtlGetNtVersionNumbers := ntdll.NewProc("RtlGetNtVersionNumbers")

	var major, minor, build uint32
	rtlGetNtVersionNumbers.Call(
		uintptr(unsafe.Pointer(&major)),
		uintptr(unsafe.Pointer(&minor)),
		uintptr(unsafe.Pointer(&build)),
	)

	build &= 0xFFFF
	return fmt.Sprintf("%d.%d.%d", major, minor, build)
}

func getKernelVersion() string {
	ntdll := syscall.NewLazyDLL("ntdll.dll")
	rtlGetNtVersionNumbers := ntdll.NewProc("RtlGetNtVersionNumbers")

	var major, minor, build uint32
	rtlGetNtVersionNumbers.Call(
		uintptr(unsafe.Pointer(&major)),
		uintptr(unsafe.Pointer(&minor)),
		uintptr(unsafe.Pointer(&build)),
	)

	build &= 0xFFFF
	return fmt.Sprintf("%d.%d.%d", major, minor, build)
}

func getVirtualizationRole() string {
	return "physical"
}
