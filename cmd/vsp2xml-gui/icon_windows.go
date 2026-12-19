package main

import (
	"log"
	"os"

	"golang.org/x/sys/windows"
)

//go:generate go run github.com/tc-hib/go-winres@v0.3.3 make --in winres.json --arch amd64

// goyui creates the window before the first update but doesn't expose its handle.
func setWindowIcon() {
	var module windows.Handle
	if err := windows.GetModuleHandleEx(windows.GET_MODULE_HANDLE_EX_FLAG_UNCHANGED_REFCOUNT, nil, &module); err != nil {
		log.Printf("get application module: %v", err)
		return
	}
	user32 := windows.NewLazySystemDLL("user32.dll")
	load := user32.NewProc("LoadImageW")
	send := user32.NewProc("SendMessageW")
	const (
		imageIcon = 1
		lrShared  = 0x8000
		wmSetIcon = 0x0080
	)
	if err := windows.EnumWindows(windows.NewCallback(func(hwnd windows.HWND, _ uintptr) uintptr {
		var pid uint32
		if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil || pid != uint32(os.Getpid()) || !windows.IsWindowVisible(hwnd) {
			return 1
		}
		for kind, size := range []uintptr{16, 32} {
			icon, _, err := load.Call(uintptr(module), 1, imageIcon, size, size, lrShared)
			if icon == 0 {
				log.Printf("load window icon: %v", err)
				continue
			}
			send.Call(uintptr(hwnd), wmSetIcon, uintptr(kind), icon)
		}
		return 1
	}), nil); err != nil {
		log.Printf("enumerate application windows: %v", err)
	}
}
