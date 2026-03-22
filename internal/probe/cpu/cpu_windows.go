//go:build windows

package cpu

import (
	"syscall"
	"unsafe"
)

func init() {
}

func getVendor() string {
	return getCPUInfo("VendorIdentifier")
}

func getModel() string {
	return getCPUInfo("ProcessorNameString")
}

func getPhysicalCores() int {
	type SYSTEM_LOGICAL_PROCESSOR_INFORMATION struct {
		Mask      uintptr
		Relation  uint32
		Processor [16]byte
		Reserved  [24]byte
	}

	const relationProcessorCore = 0

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getLogicalProcessorInformation := kernel32.NewProc("GetLogicalProcessorInformation")

	var buf []byte
	size := 0
	getLogicalProcessorInformation.Call(uintptr(0), uintptr(unsafe.Pointer(&size)))

	buf = make([]byte, size)
	ret, _, _ := getLogicalProcessorInformation.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)

	if ret == 0 {
		return 1
	}

	coreCount := 0
	for i := 0; i < len(buf); i += 32 {
		relation := *(*uint32)(unsafe.Pointer(&buf[i+8]))
		if relation == relationProcessorCore {
			coreCount++
		}
	}

	if coreCount == 0 {
		return 1
	}

	return coreCount
}

func getFrequency() int {
	return 0
}

func getInstructionSets() []string {
	sets := []string{}

	type SYSTEM_LOGICAL_PROCESSOR_INFORMATION_EX struct {
		Relation  uint32
		Size      uint32
		Processor [16]byte
	}

	const (
		relationProcessorCore            = 0
		PF_XMMI_INSTRUCTIONS_AVAILABLE   = 6
		PF_XMMI64_INSTRUCTIONS_AVAILABLE = 10
		PF_AVX_INSTRUCTIONS_AVAILABLE    = 21
	)

	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	isProcessorFeaturePresent := kernel32.NewProc("IsProcessorFeaturePresent")

	ret, _, _ := isProcessorFeaturePresent.Call(PF_XMMI_INSTRUCTIONS_AVAILABLE)
	if ret != 0 {
		sets = append(sets, "SSE")
	}

	ret, _, _ = isProcessorFeaturePresent.Call(PF_XMMI64_INSTRUCTIONS_AVAILABLE)
	if ret != 0 {
		sets = append(sets, "SSE2")
	}

	ret, _, _ = isProcessorFeaturePresent.Call(PF_AVX_INSTRUCTIONS_AVAILABLE)
	if ret != 0 {
		sets = append(sets, "AVX")
	}

	return sets
}

func getCPUInfo(key string) string {
	return ""
}
