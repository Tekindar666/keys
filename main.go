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
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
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
	}
	return event
}

func runEventLoop(db *sql.DB, loop C.CFRunLoopRef) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)

	for {
		select {
		case <-ticker.C:
			doWork(db)
		case <-sigs:
			// Restore the default handling, so a second ctrl+c still quits
			// if the run loop doesn't stop.
			signal.Stop(sigs)
			C.CFRunLoopStop(loop)
			return
		}
	}
}

func doWork(db *sql.DB) {
	if err := counts.flush(db); err != nil {
		fmt.Fprintln(os.Stderr, "flush counts:", err)
	}
}

func dbPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "keylogs")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "counter.db"), nil
}

func main() {
	path, err := dbPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "db path:", err)
		os.Exit(1)
	}
	db, err := openDB(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open db:", err)
		os.Exit(1)
	}
	defer db.Close()

	if len(os.Args) > 1 && os.Args[1] == "view" {
		if err := runViewer(db); err != nil {
			fmt.Fprintln(os.Stderr, "viewer:", err)
			os.Exit(1)
		}
		return
	}

	// The run loop belongs to one OS thread, so main must not move between threads.
	runtime.LockOSThread()

	// Key-down only. Modifier keys arrive as flags-changed events and aren't counted yet.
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
		exe, _ := os.Executable()
		fmt.Fprintf(os.Stderr, "can't create event tap: allow %s (or the terminal running it) in System Settings > Privacy & Security > Input Monitoring\n", exe)
		os.Exit(1)
	}

	source := C.CFMachPortCreateRunLoopSource(C.kCFAllocatorDefault, tap, 0)
	C.CFRunLoopAddSource(C.CFRunLoopGetCurrent(), source, C.kCFRunLoopCommonModes)
	C.CGEventTapEnable(tap, true)

	go runEventLoop(db, C.CFRunLoopGetCurrent())

	fmt.Println("listening, ctrl+c to stop")
	C.CFRunLoopRun()

	doWork(db)
}
