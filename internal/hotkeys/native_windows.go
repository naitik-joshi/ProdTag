//go:build windows

package hotkeys

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32            = windows.NewLazySystemDLL("user32.dll")
	registerHotKey    = user32.NewProc("RegisterHotKey")
	unregisterHotKey  = user32.NewProc("UnregisterHotKey")
	getMessage        = user32.NewProc("GetMessageW")
	peekMessage       = user32.NewProc("PeekMessageW")
	postThreadMessage = user32.NewProc("PostThreadMessageW")
)

const (
	hotkeyID      = 1 // Each hotkey has its own thread, so they can share an ID.
	messageQuit   = 0x0012
	messageHotkey = 0x0312
	messageUser   = 0x0400
	modNoRepeat   = 0x4000
)

// threadMessage is the Win32 MSG structure.
type threadMessage struct {
	window         uintptr
	id             uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

var windowsModifiers = map[string]uintptr{"Alt": 1, "Ctrl": 2, "Shift": 4, "Meta": 8}

var windowsKeys = keyCodes{
	named:  map[string]uintptr{"RETURN": 0x0D, "SPACE": 0x20, "LEFT": 0x25, "UP": 0x26, "RIGHT": 0x27, "DOWN": 0x28},
	f1:     0x70,
	letter: func(char byte) uintptr { return uintptr(char) },
}

// grab gives the hotkey a thread that sleeps until Windows has a message for
// it, so waiting costs no CPU.
func grab(modifiers []string, key string, pressed func()) (func(), error) {
	mask, err := modifierMask(modifiers, windowsModifiers)
	if err != nil {
		return nil, err
	}
	code, err := windowsKeys.find(key)
	if err != nil {
		return nil, err
	}
	var thread uint32
	started, done := make(chan bool), make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		var message threadMessage
		// Looking for a message creates the queue that a later quit needs.
		_, _, _ = peekMessage.Call(uintptr(unsafe.Pointer(&message)), 0, messageUser, messageUser, 0)
		thread = windows.GetCurrentThreadId()
		ok, _, _ := registerHotKey.Call(0, hotkeyID, mask|modNoRepeat, code)
		started <- ok != 0
		if ok == 0 {
			return
		}
		for {
			result, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
			if int32(result) <= 0 { // Quit, or an error.
				break
			}
			if message.id == messageHotkey {
				pressed()
			}
		}
		_, _, _ = unregisterHotKey.Call(0, hotkeyID)
	}()
	if !<-started {
		return nil, errInUse
	}
	return func() {
		_, _, _ = postThreadMessage.Call(uintptr(thread), messageQuit, 0, 0)
		<-done
	}, nil
}
