// ntcharts3d - Copyright (c) 2026 Neomantra Corp.

package main

import "syscall/js"

func init() {
	// The volume link opens the same gallery binary with tab 6 selected.
	location := js.Global().Get("location")
	if location.Truthy() && js.Global().Get("URLSearchParams").New(location.Get("search")).Call("get", "demo").String() == "volume" {
		initialTab = 6
	}
}
