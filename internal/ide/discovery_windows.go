package ide

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var assocQueryString = windows.NewLazySystemDLL("shlwapi.dll").NewProc("AssocQueryStringW")

const (
	assocExecutable   = 2 // ASSOCSTR_EXECUTABLE
	assocFriendlyName = 4 // ASSOCSTR_FRIENDLYAPPNAME
)

// Query the registered edit verb for this file type. Windows handles the
// verb's arguments, including associations that dispatch through DDE or COM.
func editAssociation(ext *uint16, kind uintptr) string {
	verb, _ := windows.UTF16PtrFromString("edit")
	var size uint32
	hr, _, _ := assocQueryString.Call(0, kind, uintptr(unsafe.Pointer(ext)), uintptr(unsafe.Pointer(verb)), 0, uintptr(unsafe.Pointer(&size)))
	if hr != 1 || size == 0 { // S_FALSE reports the required buffer size.
		return ""
	}
	buf := make([]uint16, size)
	hr, _, _ = assocQueryString.Call(0, kind, uintptr(unsafe.Pointer(ext)), uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if hr != 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

func systemEditors(_ context.Context, file string) ([]Option, string) {
	extension := filepath.Ext(file)
	if extension == "" {
		return nil, ""
	}
	ext, err := windows.UTF16PtrFromString(extension)
	if err != nil {
		return nil, ""
	}
	bin := editAssociation(ext, assocExecutable)
	if !filepath.IsAbs(bin) {
		return nil, ""
	}
	if _, err := exec.LookPath(bin); err != nil {
		return nil, ""
	}
	name := editAssociation(ext, assocFriendlyName)
	if name == "" {
		name = filepath.Base(bin)
	}
	return []Option{registeredOption(strings.ToLower(filepath.Base(bin)), name, windowsEditVerb{}, bin)}, ""
}

type windowsEditVerb struct{}

func (windowsEditVerb) OpenFile(ctx context.Context, loc Location) (Command, error) {
	file, err := windows.UTF16PtrFromString(loc.Path)
	if err != nil {
		return nil, err
	}
	verb, _ := windows.UTF16PtrFromString("edit")
	return backgroundCommand(func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
	}), nil
}
