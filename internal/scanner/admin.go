package scanner

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// IsElevated reports whether the current process runs with administrator rights.
func IsElevated() bool {
	var token windows.Token
	err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token)
	if err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}

// ShellExecuteInfo mirrors the Windows SHELLEXECUTEINFOW structure.
type ShellExecuteInfo struct {
	Size       uint32
	FMask      uint32
	Hwnd       windows.HWND
	Verb       *uint16
	File       *uint16
	Parameters *uint16
	Directory  *uint16
	Show       int32
	HInstApp   windows.Handle
	IDList     uintptr
	Class      windows.GUID
	ClassKey   windows.Handle
	HotKey     uint32
	Icon       windows.Handle
	Notify     windows.Handle
	Process    windows.Handle
}

var (
	modShell32         = windows.NewLazySystemDLL("shell32.dll")
	procShellExecuteEx = modShell32.NewProc("ShellExecuteExW")
)

const (
	seeMaskNOCLOSEPROCESS = 0x00000040
	sW_SHOW               = 5
)

// shellExecuteEx wraps ShellExecuteExW.
func shellExecuteEx(info *ShellExecuteInfo) bool {
	ret, _, _ := procShellExecuteEx.Call(uintptr(unsafe.Pointer(info)))
	return ret != 0
}

// RestartAsAdmin relaunches the current executable via the "runas" verb to
// trigger a UAC prompt, passing through the same arguments.
func RestartAsAdmin(args []string) error {
	exePath := selfExe()
	if exePath == "" {
		return fmt.Errorf("cannot resolve own executable path")
	}
	exe, err := windows.UTF16PtrFromString(exePath)
	if err != nil {
		return fmt.Errorf("encode exe path: %w", err)
	}
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return fmt.Errorf("encode verb: %w", err)
	}
	var paramsPtr *uint16
	if params := joinArgs(args); params != "" {
		paramsPtr, err = windows.UTF16PtrFromString(params)
		if err != nil {
			return fmt.Errorf("encode args: %w", err)
		}
	}
	info := &ShellExecuteInfo{
		Size:       uint32(unsafe.Sizeof(ShellExecuteInfo{})),
		FMask:      seeMaskNOCLOSEPROCESS,
		Verb:       verb,
		File:       exe,
		Parameters: paramsPtr,
		Show:       sW_SHOW,
	}
	if !shellExecuteEx(info) {
		return fmt.Errorf("ShellExecuteEx failed: %v", windows.GetLastError())
	}
	if info.Process != 0 {
		windows.CloseHandle(info.Process)
	}
	return nil
}

func selfExe() string {
	buf := make([]uint16, windows.MAX_PATH)
	n, err := windows.GetModuleFileName(0, &buf[0], uint32(len(buf)))
	if err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func joinArgs(args []string) string {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		if needsQuote(a) {
			parts = append(parts, `"`+a+`"`)
		} else {
			parts = append(parts, a)
		}
	}
	return strings.Join(parts, " ")
}

func needsQuote(s string) bool {
	if s == "" {
		return true
	}
	for _, c := range s {
		if c == ' ' || c == '\t' || c == '"' {
			return true
		}
	}
	return false
}
