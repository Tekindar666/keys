package main

/*
#cgo LDFLAGS: -framework ApplicationServices
#include <ApplicationServices/ApplicationServices.h>

CGEventRef onEvent(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *info);
*/
import "C"

import (
	"database/sql"
	"fmt"
	"os"
	"runtime"
	"time"
	"unsafe"
)

var (
	tap    C.CFMachPortRef
	counts = newCounter()
)

//export onEvent
func onEvent(proxy C.CGEventTapProxy, typ C.CGEventType, event C.CGEventRef, info unsafe.Pointer) C.CGEventRef {
	switch typ {
	case C.kCGEventTapDisabledByTimeout, C.kCGEventTapDisabledByUserInput:
		C.CGEventTapEnable(tap, true)
	case C.kCGEventKeyDown:
		// skip repeated keypress
		if C.CGEventGetIntegerValueField(event, C.kCGKeyboardEventAutorepeat) != 0 {
			break
		}
		code := C.CGEventGetIntegerValueField(event, C.kCGKeyboardEventKeycode)

		counts.add(int64(code))
		// fmt.Println("key down:", keyName(int64(code)))
	}
	return event
}

func runEventLoop(db *sql.DB) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		doWork(db)
	}
}

func doWork(db *sql.DB) {
	if err := counts.flush(db); err != nil {
		fmt.Fprintln(os.Stderr, "flush counts:", err)
	}
}

func main() {
	// todo: initialize actual counter.db
	db, err := openDB("./counter.db")
	if err != nil {
		fmt.Fprintln(os.Stderr, "open db:", err)
		os.Exit(1)
	}
	go runEventLoop(db)

	runtime.LockOSThread()
	// todo: add more comment here to explain whats going on
	// monitor keydown and keyup
	mask := C.CGEventMask(1 << C.kCGEventKeyDown)
	tap = C.CGEventTapCreate(
		C.kCGSessionEventTap,
		C.kCGHeadInsertEventTap,
		C.kCGEventTapOptionListenOnly,
		mask,
		C.CGEventTapCallBack(C.onEvent),
		nil,
	)
	if tap == 0 {
		fmt.Fprintln(os.Stderr, "can't create event tap: allow your terminal app in System Settings > Privacy & Security > Input Monitoring")
		os.Exit(1)
	}

	source := C.CFMachPortCreateRunLoopSource(C.kCFAllocatorDefault, tap, 0)
	C.CFRunLoopAddSource(C.CFRunLoopGetCurrent(), source, C.kCFRunLoopCommonModes)
	C.CGEventTapEnable(tap, true)

	fmt.Println("listening, ctrl+c to stop")
	C.CFRunLoopRun()
}
