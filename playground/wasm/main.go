// Copyright 2026 Vlad-Andrei Minciunescu
// SPDX-License-Identifier: Apache-2.0

//go:build js && wasm

// Command wasm is the library as the playground page loads it.
package main

import (
	"syscall/js"

	"github.com/friendeyes/svgsanitize/playground/bridge"
)

var version = "unknown"

func run(_ js.Value, arguments []js.Value) any {
	input := make([]byte, arguments[0].Get("length").Int())
	js.CopyBytesToGo(input, arguments[0])
	result := bridge.Run(input, bridge.Options{
		AllowRasterImages:      arguments[1].Bool(),
		AcceptMissingNamespace: arguments[2].Bool(),
	})
	removals := make([]any, len(result.Removals))
	for i, r := range result.Removals {
		removals[i] = map[string]any{
			"kind":   r.Kind,
			"name":   r.Name,
			"reason": r.Reason,
			"line":   r.Line,
			"column": r.Column,
		}
	}
	return map[string]any{
		"output":     result.Output,
		"refused":    result.Refused,
		"adjustable": result.Adjustable,
		"removals":   removals,
		"omitted":    result.Omitted,
	}
}

func main() {
	js.Global().Set("svgsanitizeVersion", version)
	js.Global().Set("svgsanitizeRun", js.FuncOf(run))
	select {}
}
