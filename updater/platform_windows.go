//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var createMutex = kernel.NewProc("CreateMutexW")
var closeHandle = kernel.NewProc("CloseHandle")

func acquire() (func(), error) {
	name, _ := syscall.UTF16PtrFromString("Local\\DVK.Ladybird.Windows.Updater")
	h, _, err := createMutex.Call(0, 1, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return nil, err
	}
	if err == syscall.Errno(183) {
		closeHandle.Call(h)
		return nil, nil
	}
	return func() { closeHandle.Call(h) }, nil
}
func reportError(msg string) {
	user := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
	m, _ := syscall.UTF16PtrFromString(msg)
	t, _ := syscall.UTF16PtrFromString("Ladybird Windows (unofficial)")
	user.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 16)
}

// MoveFileEx replaces the pointer atomically on the same volume and flushes
// the move. It never modifies the actual running browser binaries.
func replaceFile(from, to string) error {
	src, err := syscall.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := syscall.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	r, _, e := kernel.NewProc("MoveFileExW").Call(uintptr(unsafe.Pointer(src)), uintptr(unsafe.Pointer(dst)), 0x1|0x8)
	if r == 0 {
		return e
	}
	return nil
}
