package main

import "database/sql"

type finger int

const (
	unmapped finger = iota
	leftPinky
	leftRing
	leftMiddle
	leftIndex
	leftThumb
	rightThumb
	rightIndex
	rightMiddle
	rightRing
	rightPinky
)

var fingerNames = map[finger]string{
	leftPinky:   "left pinky",
	leftRing:    "left ring",
	leftMiddle:  "left middle",
	leftIndex:   "left index",
	leftThumb:   "left thumb",
	rightThumb:  "right thumb",
	rightIndex:  "right index",
	rightMiddle: "right middle",
	rightRing:   "right ring",
	rightPinky:  "right pinky",
}

// From the Glove80 layout good_stuff_v1.73 (Base, Number and Symbol layers).
// A keycode sent from several positions goes to the one that sends it without
// modifiers: 1 is the Number layer's 1, not ⌘1 on the top row, and - is the
// Symbol layer's -, not the shifted _ on the other hand.
var fingerByKey = map[string]finger{
	"a": leftPinky, "q": leftPinky, "z": leftPinky, "0": leftPinky,
	"tab": leftPinky, "control": leftPinky, "option": leftPinky,
	"f1": leftPinky, "f11": leftPinky,

	"s": leftRing, "w": leftRing, "x": leftRing, "1": leftRing, "4": leftRing,
	"7": leftRing, "`": leftRing, "f2": leftRing, "page down": leftRing,

	"d": leftMiddle, "e": leftMiddle, "c": leftMiddle, "2": leftMiddle,
	"5": leftMiddle, "8": leftMiddle, "-": leftMiddle, "'": leftMiddle,
	"f3": leftMiddle,

	"f": leftIndex, "g": leftIndex, "r": leftIndex, "t": leftIndex,
	"v": leftIndex, "b": leftIndex, "3": leftIndex, "6": leftIndex,
	"9": leftIndex, "=": leftIndex, "f4": leftIndex, "f5": leftIndex,
	"page up": leftIndex,

	"shift": leftThumb, "command": leftThumb, "delete": leftThumb,
	"escape": leftThumb,

	"space": rightThumb, "return": rightThumb, "right shift": rightThumb,
	"caps lock": rightThumb,

	"h": rightIndex, "j": rightIndex, "y": rightIndex, "u": rightIndex,
	"n": rightIndex, "m": rightIndex, "]": rightIndex, "left": rightIndex,
	"down": rightIndex, "f6": rightIndex, "f7": rightIndex,

	"k": rightMiddle, "i": rightMiddle, ",": rightMiddle, "[": rightMiddle,
	"up": rightMiddle, "f8": rightMiddle,

	"l": rightRing, "o": rightRing, ".": rightRing, `\`: rightRing,
	"right": rightRing, "f9": rightRing,

	"p": rightPinky, ";": rightPinky, "/": rightPinky, "forward delete": rightPinky,
	"right control": rightPinky, "right option": rightPinky,
	"f10": rightPinky, "f12": rightPinky,
}

func keyFinger(code int64) finger {
	return fingerByKey[keyName(code)]
}

func (f finger) dbValue() sql.NullInt64 {
	return sql.NullInt64{Int64: int64(f), Valid: f != unmapped}
}
