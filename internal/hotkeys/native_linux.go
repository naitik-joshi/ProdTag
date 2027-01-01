//go:build linux && cgo

package hotkeys

/*
#cgo LDFLAGS: -lX11
#include <errno.h>
#include <poll.h>
#include <X11/Xlib.h>
#include <X11/XKBlib.h>

enum { GRABBED, IN_USE, NO_SUCH_KEY };

static int grab_refused;

// Without a handler, Xlib ends the whole program when a key is already taken.
static int on_error(Display *display, XErrorEvent *event) {
	(void)display;
	if (event->error_code == BadAccess) grab_refused = 1;
	return 0;
}

static void prepare(void) {
	XInitThreads();
	XSetErrorHandler(on_error);
}

static int grab_key(Display *display, unsigned long symbol, unsigned int modifiers) {
	// Caps Lock and Num Lock count as modifiers, so each state needs a grab.
	const unsigned int locks[] = {0, LockMask, Mod2Mask, LockMask | Mod2Mask};
	KeyCode code = XKeysymToKeycode(display, symbol);
	if (code == 0) return NO_SUCH_KEY;
	grab_refused = 0;
	for (int i = 0; i < 4; i++) {
		XGrabKey(display, code, modifiers | locks[i], DefaultRootWindow(display), False, GrabModeAsync, GrabModeAsync);
	}
	XkbSetDetectableAutoRepeat(display, True, NULL);
	XSync(display, False);
	return grab_refused ? IN_USE : GRABBED;
}

// wait_for_press sleeps until the key goes down. It returns 0 once wake closes.
static int wait_for_press(Display *display, int wake, int *held) {
	for (;;) {
		while (XPending(display) > 0) {
			XEvent event;
			XNextEvent(display, &event);
			if (event.type == KeyRelease) *held = 0;
			if (event.type == KeyPress && !*held) {
				*held = 1;
				return 1;
			}
		}
		struct pollfd files[2] = {{ConnectionNumber(display), POLLIN, 0}, {wake, POLLIN, 0}};
		if (poll(files, 2, -1) < 0 && errno != EINTR) return 0;
		if (files[1].revents != 0) return 0;
	}
}
*/
import "C"

import (
	"errors"
	"os"
	"strings"
	"sync"
)

var prepareX11 sync.Once

var x11Modifiers = map[string]uintptr{"Shift": C.ShiftMask, "Ctrl": C.ControlMask, "Alt": C.Mod1Mask, "Meta": C.Mod4Mask}

// X11 names keys by keysym. Letters and digits are their lower-case ASCII code.
var x11Keys = keyCodes{
	named:  map[string]uintptr{"SPACE": 0x20, "RETURN": 0xFF0D, "LEFT": 0xFF51, "UP": 0xFF52, "RIGHT": 0xFF53, "DOWN": 0xFF54},
	f1:     0xFFBE,
	letter: func(char byte) uintptr { return uintptr(strings.ToLower(string(char))[0]) },
}

// grab opens one connection per hotkey; closing it gives the key back. If the
// X server itself goes away, Xlib ends the agent, which is the end of the
// desktop session.
func grab(modifiers []string, key string, pressed func()) (func(), error) {
	mask, err := modifierMask(modifiers, x11Modifiers)
	if err != nil {
		return nil, err
	}
	symbol, err := x11Keys.find(key)
	if err != nil {
		return nil, err
	}
	prepareX11.Do(func() { C.prepare() })
	display := C.XOpenDisplay(nil)
	if display == nil {
		return nil, errors.New("The X11 display cannot be reached.")
	}
	switch C.grab_key(display, C.ulong(symbol), C.uint(mask)) {
	case C.IN_USE:
		C.XCloseDisplay(display)
		return nil, errInUse
	case C.NO_SUCH_KEY:
		C.XCloseDisplay(display)
		return nil, errors.New("This keyboard has no such key.")
	}
	wake, closeWake, err := os.Pipe()
	if err != nil {
		C.XCloseDisplay(display)
		return nil, err
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		held := C.int(0)
		for C.wait_for_press(display, C.int(wake.Fd()), &held) == 1 {
			pressed()
		}
		C.XCloseDisplay(display)
		_ = wake.Close()
	}()
	return func() { _ = closeWake.Close(); <-done }, nil
}
