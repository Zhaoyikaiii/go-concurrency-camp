package ide

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func findGoLandParent() string {
	return goLandAncestor(uint32(os.Getppid()), windowsProcess)
}

func goLandAncestor(pid uint32, lookup func(uint32) (string, uint32)) string {
	for depth := 0; depth < 10 && pid != 0; depth++ {
		path, parent := lookup(pid)
		switch strings.ToLower(filepath.Base(path)) {
		case "goland.exe", "goland64.exe":
			return path
		}
		pid = parent
	}
	return ""
}

func windowsProcess(pid uint32) (imagePath string, parent uint32) {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", 0
	}
	defer windows.CloseHandle(process)
	var image [32768]uint16
	size := uint32(len(image))
	if windows.QueryFullProcessImageName(process, 0, &image[0], &size) == nil {
		imagePath = windows.UTF16ToString(image[:size])
	}
	var info windows.PROCESS_BASIC_INFORMATION
	if windows.NtQueryInformationProcess(process, windows.ProcessBasicInformation, unsafe.Pointer(&info), uint32(unsafe.Sizeof(info)), nil) == nil {
		parent = uint32(info.InheritedFromUniqueProcessId)
	}
	return imagePath, parent
}
