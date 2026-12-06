package clipboard

import (
	"fmt"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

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
)

const (
	clipboardUnicodeText  = 13
	globalMoveable        = 0x0002
	clipboardOpenAttempts = 10
	clipboardRetryDelay   = 20 * time.Millisecond
)

func Copy(text string) error {
	utf16Text, err := windows.UTF16FromString(text)
	if err != nil {
		return err
	}
	historyExclusionName, err := windows.UTF16PtrFromString("ExcludeClipboardContentFromMonitorProcessing")
	if err != nil {
		return err
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := waitForClipboard(); err != nil {
		return err
	}
	defer closeClipboard.Call()

	if emptied, _, callErr := emptyClipboard.Call(); emptied == 0 {
		return fmt.Errorf("impossible de vider le presse-papier : %w", callErr)
	}

	historyExclusion, _, callErr := registerClipboardFormat.Call(uintptr(unsafe.Pointer(historyExclusionName)))
	if historyExclusion == 0 {
		return fmt.Errorf("impossible d'exclure le mot de passe de l'historique : %w", callErr)
	}
	exclusionMarker := []uint16{0}
	if err := putOnClipboard(historyExclusion, exclusionMarker); err != nil {
		return err
	}
	return putOnClipboard(clipboardUnicodeText, utf16Text)
}

func waitForClipboard() error {
	var lastErr error
	for attempt := 0; attempt < clipboardOpenAttempts; attempt++ {
		opened, _, callErr := openClipboard.Call(0)
		if opened != 0 {
			return nil
		}
		lastErr = callErr
		time.Sleep(clipboardRetryDelay)
	}
	return fmt.Errorf("presse-papier inaccessible : %w", lastErr)
}

func putOnClipboard(format uintptr, content []uint16) error {
	byteCount := uintptr(len(content)) * unsafe.Sizeof(content[0])
	memory, _, callErr := globalAlloc.Call(globalMoveable, byteCount)
	if memory == 0 {
		return fmt.Errorf("allocation pour le presse-papier impossible : %w", callErr)
	}
	destination, _, callErr := globalLock.Call(memory)
	if destination == 0 {
		globalFree.Call(memory)
		return fmt.Errorf("verrouillage de la mémoire impossible : %w", callErr)
	}
	rtlMoveMemory.Call(destination, uintptr(unsafe.Pointer(&content[0])), byteCount)
	globalUnlock.Call(memory)

	if stored, _, callErr := setClipboardData.Call(format, memory); stored == 0 {
		globalFree.Call(memory)
		return fmt.Errorf("écriture dans le presse-papier impossible : %w", callErr)
	}
	return nil
}
