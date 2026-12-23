//go:build windows

package main

import (
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows Installer learns what was typed in a field only when the user
// leaves it, so on its own it can neither disable Next as soon as a
// required field is cleared nor enable it while the user types. The
// wizard starts "ib-run.exe --watch NEXT" next to itself to do that: it
// looks at the fields several times a second and sets the button.
//
// A required field is one under a label that ends with requiredMark. If
// this program does not run, Next just stays enabled and the wizard asks
// for the missing fields when it is clicked.
const requiredMark = " *:"

const (
	watchInterval = 60 // milliseconds
	wmGetTextLen  = 0x000E
	emLineLength  = 0x00C1
	smtoAbortHung = 0x0002
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	procEnumWindows     = user32.NewProc("EnumWindows")
	procEnumChildren    = user32.NewProc("EnumChildWindows")
	procGetWindowText   = user32.NewProc("GetWindowTextW")
	procGetWindowRect   = user32.NewProc("GetWindowRect")
	procIsWindowEnabled = user32.NewProc("IsWindowEnabled")
	procEnableWindow    = user32.NewProc("EnableWindow")
	procSendMsgTimeout  = user32.NewProc("SendMessageTimeoutW")
)

type child struct {
	hwnd        windows.HWND
	class, text string
	rect        windows.Rect
}

// watch runs until the installer that started it ends, or until it starts
// installing.
func watch(next string) int {
	installer := uint32(os.Getppid())
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, installer)
	if err != nil {
		return 1
	}
	defer windows.CloseHandle(process)

	// Callbacks are created once: Windows allows a limited number of them.
	var dialogs []windows.HWND
	onWindow := syscall.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		var pid uint32
		windows.GetWindowThreadProcessId(h, &pid)
		if pid == installer && windows.IsWindowVisible(h) && strings.HasPrefix(className(h), "MsiDialog") {
			dialogs = append(dialogs, h)
		}
		return 1
	})
	var children []child
	onChild := syscall.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		c := child{hwnd: h, class: strings.ToLower(className(h)), text: windowText(h)}
		procGetWindowRect.Call(uintptr(h), uintptr(unsafe.Pointer(&c.rect)))
		children = append(children, c)
		return 1
	})

	for {
		if e, _ := windows.WaitForSingleObject(process, watchInterval); e != uint32(windows.WAIT_TIMEOUT) {
			return 0
		}
		dialogs = dialogs[:0]
		procEnumWindows.Call(onWindow, 0)
		for _, d := range dialogs {
			children = children[:0]
			procEnumChildren.Call(uintptr(d), onChild, 0)
			for _, c := range children {
				if strings.Contains(c.class, "progress") {
					return 0
				}
			}
			update(children, next)
		}
	}
}

// update sets the Next button of one dialog, if it has required fields.
func update(children []child, next string) {
	var button *child
	hasRequired, filled := false, true
	for i, c := range children {
		if c.class == "button" && c.text == next {
			button = &children[i]
		}
		if !strings.HasSuffix(c.text, requiredMark) {
			continue
		}
		if field := fieldBelow(children, c); field != nil {
			hasRequired = true
			filled = filled && textLength(field.hwnd) > 0
		}
	}
	if button == nil || !hasRequired || isEnabled(button.hwnd) == filled {
		return
	}
	var on uintptr
	if filled {
		on = 1
	}
	procEnableWindow.Call(uintptr(button.hwnd), on)
}

// fieldBelow returns the edit field that is nearest below a label.
func fieldBelow(children []child, label child) *child {
	var best *child
	for i, c := range children {
		if strings.Contains(c.class, "edit") && c.rect.Top > label.rect.Top &&
			(best == nil || c.rect.Top < best.rect.Top) {
			best = &children[i]
		}
	}
	return best
}

// textLength is the length of the text in an edit field. Windows does not
// tell other programs the text of a password field, so for an empty answer
// it also asks for the length of the line.
func textLength(h windows.HWND) uintptr {
	for _, message := range []uintptr{wmGetTextLen, emLineLength} {
		var n uintptr
		ok, _, _ := procSendMsgTimeout.Call(uintptr(h), message, 0, 0, smtoAbortHung, 200, uintptr(unsafe.Pointer(&n)))
		if ok == 0 {
			return 1 // no answer: do not block the user
		}
		if n > 0 {
			return n
		}
	}
	return 0
}

func isEnabled(h windows.HWND) bool {
	r, _, _ := procIsWindowEnabled.Call(uintptr(h))
	return r != 0
}

func className(h windows.HWND) string {
	var buf [64]uint16
	n, _ := windows.GetClassName(h, &buf[0], int32(len(buf)))
	return windows.UTF16ToString(buf[:n])
}

func windowText(h windows.HWND) string {
	var buf [512]uint16
	procGetWindowText.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf[:])
}
