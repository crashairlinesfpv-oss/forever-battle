//go:build windows

package pick

import (
	"syscall"
	"unsafe"
)

const (
	bifReturnOnlyDirs = 0x00000001
	bifNewDialogStyle = 0x00000040
	bifEditBox        = 0x00000010
	bffmInitialized   = 1
	bffmSetSelection  = 0x0400 + 103
	coinitApartment   = 0x2
)

var browseInitial *uint16

// Folder opens the Windows folder chooser. suggested is highlighted when set.
func Folder(suggested, instructions string) (string, bool) {
	ole32 := syscall.NewLazyDLL("ole32.dll")
	shell32 := syscall.NewLazyDLL("shell32.dll")
	user32 := syscall.NewLazyDLL("user32.dll")
	coInit := ole32.NewProc("CoInitializeEx")
	coUninit := ole32.NewProc("CoUninitialize")
	browse := shell32.NewProc("SHBrowseForFolderW")
	getPath := shell32.NewProc("SHGetPathFromIDListW")
	freeMem := ole32.NewProc("CoTaskMemFree")
	sendMessage := user32.NewProc("SendMessageW")

	hr, _, _ := coInit.Call(0, coinitApartment)
	if hr == 0 {
		defer coUninit.Call()
	}

	title, err := syscall.UTF16PtrFromString(instructions)
	if err != nil {
		return "", false
	}
	display := make([]uint16, 260)
	if suggested != "" {
		browseInitial, _ = syscall.UTF16PtrFromString(suggested)
	} else {
		browseInitial = nil
	}
	info := browseInfo{
		displayName: &display[0],
		title:       title,
		flags:       bifReturnOnlyDirs | bifNewDialogStyle | bifEditBox,
		callback:    syscall.NewCallback(browseCallback),
	}
	// Keep the callback target referenced for the duration of the dialog.
	callbackSend = sendMessage
	pidl, _, _ := browse.Call(uintptr(unsafe.Pointer(&info)))
	browseInitial = nil
	callbackSend = nil
	if pidl == 0 {
		return "", false
	}
	defer freeMem.Call(pidl)
	buf := make([]uint16, 260)
	ok, _, _ := getPath.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	if ok == 0 {
		return "", false
	}
	return syscall.UTF16ToString(buf), true
}

var callbackSend *syscall.LazyProc

func browseCallback(hwnd, msg, _, _ uintptr) uintptr {
	if msg == bffmInitialized && browseInitial != nil && callbackSend != nil {
		callbackSend.Call(hwnd, bffmSetSelection, 1, uintptr(unsafe.Pointer(browseInitial)))
	}
	return 0
}

type browseInfo struct {
	owner       uintptr
	root        uintptr
	displayName *uint16
	title       *uint16
	flags       uint32
	callback    uintptr
	param       uintptr
	image       int32
}
