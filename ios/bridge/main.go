//go:build ios

// The iPhone app calls the journal through these two functions.
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"unsafe"

	"github.com/BrandonEssex/9mm_journal/phone"
)

var app phone.App

//export NineCall
func NineCall(ask *C.char) *C.char { return C.CString(string(app.Call([]byte(C.GoString(ask))))) }

//export NineFree
func NineFree(s *C.char) { C.free(unsafe.Pointer(s)) }

func main() {}
