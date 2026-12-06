package console

import (
	"os"
	"unsafe"

	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/windows"
)

var getConsoleProcessList = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleProcessList")

func IsTerminal(file *os.File) bool {
	return term.IsTerminal(file.Fd())
}

func HasOwnConsole() bool {
	processIDs := make([]uint32, 2)
	attached, _, _ := getConsoleProcessList.Call(uintptr(unsafe.Pointer(&processIDs[0])), uintptr(len(processIDs)))
	return attached == 1
}
