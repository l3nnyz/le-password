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

var privacyFormatNames = []string{
	"ExcludeClipboardContentFromMonitorProcessing",
	"CanIncludeInClipboardHistory",
	"CanUploadToCloudClipboard",
}

func Copy(text string) error {
	utf16Text, err := windows.UTF16FromString(text)
	if err != nil {
		return err
	}
	textBytes := unsafe.Slice((*byte)(unsafe.Pointer(&utf16Text[0])), len(utf16Text)*int(unsafe.Sizeof(utf16Text[0])))

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := waitForClipboard(); err != nil {
		return err
	}
	defer closeClipboard.Call()

	if emptied, _, callErr := emptyClipboard.Call(); emptied == 0 {
		return fmt.Errorf("impossible de vider le presse-papier : %w", callErr)
	}

	for _, formatName := range privacyFormatNames {
		if err := disallowWithFormat(formatName); err != nil {
			return err
		}
	}
	return putOnClipboard(clipboardUnicodeText, textBytes)
}

func disallowWithFormat(formatName string) error {
	formatNamePtr, err := windows.UTF16PtrFromString(formatName)
	if err != nil {
		return err
	}
	privacyFormat, _, callErr := registerClipboardFormat.Call(uintptr(unsafe.Pointer(formatNamePtr)))
	if privacyFormat == 0 {
		return fmt.Errorf("impossible d'enregistrer le format %s : %w", formatName, callErr)
	}
	disallowedDword := make([]byte, 4)
	return putOnClipboard(privacyFormat, disallowedDword)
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

func putOnClipboard(format uintptr, content []byte) error {
	byteCount := uintptr(len(content))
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
