package main

import "golang.org/x/sys/windows"

var (
	bcrypt   = windows.NewLazySystemDLL("bcrypt.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	BCryptGenRandom = bcrypt.NewProc("BCryptGenRandom")

	openClipboard           = user32.NewProc("OpenClipboard")
	emptyClipboard          = user32.NewProc("EmptyClipboard")
	setClipboardData        = user32.NewProc("SetClipboardData")
	closeClipboard          = user32.NewProc("CloseClipboard")
	registerClipboardFormat = user32.NewProc("RegisterClipboardFormatW")

	globalAlloc   = kernel32.NewProc("GlobalAlloc")
	globalLock    = kernel32.NewProc("GlobalLock")
	globalUnlock  = kernel32.NewProc("GlobalUnlock")
	globalFree    = kernel32.NewProc("GlobalFree")
	rtlMoveMemory = kernel32.NewProc("RtlMoveMemory")

	getConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
)

const (
	bcryptUseSystemPreferredRNG = 0x00000002
	clipboardUnicodeText        = 13
	globalMoveable              = 0x0002
)
