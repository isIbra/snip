package clipboard

import (
	"syscall"
	"unsafe"
)

const (
	cfText     = 1
	cfUnicode  = 13
	gmemMoveable = 0x0002
)

var (
	user32                     = syscall.NewLazyDLL("user32.dll")
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	procOpenClipboard          = user32.NewProc("OpenClipboard")
	procCloseClipboard         = user32.NewProc("CloseClipboard")
	procEmptyClipboard         = user32.NewProc("EmptyClipboard")
	procGetClipboardData       = user32.NewProc("GetClipboardData")
	procSetClipboardData       = user32.NewProc("SetClipboardData")
	procGlobalAlloc            = kernel32.NewProc("GlobalAlloc")
	procGlobalFree             = kernel32.NewProc("GlobalFree")
	procGlobalLock             = kernel32.NewProc("GlobalLock")
	procGlobalUnlock           = kernel32.NewProc("GlobalUnlock")
	procGlobalSize             = kernel32.NewProc("GlobalSize")
	procWideCharToMultiByte    = kernel32.NewProc("WideCharToMultiByte")
	procMultiByteToWideChar    = kernel32.NewProc("MultiByteToWideChar")
)

// ReadText reads text from the clipboard
func ReadText() (string, error) {
	// Open clipboard
	ret, _, _ := procOpenClipboard.Call(0)
	if ret == 0 {
		return "", syscall.GetLastError()
	}
	defer procCloseClipboard.Call()

	// Get clipboard data
	h, _, _ := procGetClipboardData.Call(cfUnicode)
	if h == 0 {
		return "", syscall.GetLastError()
	}

	// Lock memory and get pointer
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return "", syscall.GetLastError()
	}
	defer procGlobalUnlock.Call(h)

	// Get size of data
	size, _, _ := procGlobalSize.Call(h)
	if size == 0 {
		return "", syscall.GetLastError()
	}

	// Convert to Go string
	text := make([]uint16, size/2)
	for i := range text {
		text[i] = *(*uint16)(unsafe.Pointer(ptr + uintptr(i*2)))
		if text[i] == 0 {
			text = text[:i]
			break
		}
	}

	return syscall.UTF16ToString(text), nil
}

// WriteText writes text to the clipboard
func WriteText(text string) error {
	// Convert to UTF-16
	utf16Text, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}

	// Open clipboard
	ret, _, _ := procOpenClipboard.Call(0)
	if ret == 0 {
		return syscall.GetLastError()
	}
	defer procCloseClipboard.Call()

	// Empty clipboard
	procEmptyClipboard.Call()

	// Allocate memory
	size := uintptr(len(utf16Text) * 2)
	h, _, _ := procGlobalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return syscall.GetLastError()
	}

	// Lock memory and get pointer
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		procGlobalFree.Call(h)
		return syscall.GetLastError()
	}

	// Copy data
	for i, r := range utf16Text {
		*(*uint16)(unsafe.Pointer(ptr + uintptr(i*2))) = r
	}

	// Unlock and set clipboard data
	procGlobalUnlock.Call(h)
	ret, _, _ = procSetClipboardData.Call(cfUnicode, h)
	if ret == 0 {
		procGlobalFree.Call(h)
		return syscall.GetLastError()
	}

	return nil
}