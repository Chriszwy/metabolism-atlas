package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

func show(url string) error {
	// Invoke the system URL handler directly. The URL is generated locally.
	p, err := syscall.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	fn := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	r, _, _ := fn.Call(0, 0, uintptr(unsafe.Pointer(p)), 0, 0, 1)
	runtime.KeepAlive(p)
	if r <= 32 {
		return fmt.Errorf("browser launch failed (%d)", r)
	}
	return nil
}
