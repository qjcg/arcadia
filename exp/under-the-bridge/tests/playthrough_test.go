// Package tests runs the headless playthrough (playthrough.ts) without
// Node: esbuild bundles it with the game code it imports, and goja, a
// JavaScript engine in Go, runs it.
//
//	go test ./exp/under-the-bridge/tests
package tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dop251/goja"
	"github.com/evanw/esbuild/pkg/api"
)

func TestPlaythrough(t *testing.T) {
	res := api.Build(api.BuildOptions{
		EntryPoints: []string{"playthrough.ts"},
		Bundle:      true,
		Format:      api.FormatIIFE,
		Platform:    api.PlatformNeutral,
		// goja implements ES5.1 plus most of ES2015+; let esbuild lower
		// the newer syntax.
		Target:   api.ES2017,
		Write:    false,
		LogLevel: api.LogLevelSilent,
	})
	if len(res.Errors) > 0 {
		msgs := api.FormatMessages(res.Errors, api.FormatMessagesOptions{Kind: api.ErrorMessage})
		t.Fatalf("bundle playthrough.ts:\n%s", strings.Join(msgs, "\n"))
	}
	if len(res.OutputFiles) != 1 {
		t.Fatalf("esbuild wrote %d files, want 1", len(res.OutputFiles))
	}

	vm := goja.New()
	logTo := func(prefix string) func(goja.FunctionCall) goja.Value {
		return func(call goja.FunctionCall) goja.Value {
			parts := make([]string, len(call.Arguments))
			for i, a := range call.Arguments {
				parts[i] = a.String()
			}
			t.Log(prefix + strings.Join(parts, " "))
			return goja.Undefined()
		}
	}
	console := vm.NewObject()
	if err := console.Set("log", logTo("")); err != nil {
		t.Fatal(err)
	}
	if err := console.Set("error", logTo("")); err != nil {
		t.Fatal(err)
	}
	if err := vm.Set("console", console); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunScript("playthrough.js", string(res.OutputFiles[0].Contents)); err != nil {
		var exc *goja.Exception
		if ok := asException(err, &exc); ok {
			t.Fatalf("playthrough failed: %s", exc.Value().String())
		}
		t.Fatalf("playthrough failed: %v", err)
	}
}

func asException(err error, out **goja.Exception) bool {
	exc, ok := err.(*goja.Exception)
	if ok {
		*out = exc
	}
	return ok
}

// Fail is here so a broken assertion helper cannot pass silently: the
// helper must throw on a false check.
func TestAssertThrows(t *testing.T) {
	res := api.Build(api.BuildOptions{
		Stdin: &api.StdinOptions{
			Contents:   `import * as assert from "./assert"; assert.equal(1, 2);`,
			ResolveDir: ".",
			Loader:     api.LoaderTS,
		},
		Bundle:   true,
		Format:   api.FormatIIFE,
		Target:   api.ES2017,
		Write:    false,
		LogLevel: api.LogLevelSilent,
	})
	if len(res.Errors) > 0 {
		t.Fatal(fmt.Sprint(res.Errors))
	}
	_, err := goja.New().RunString(string(res.OutputFiles[0].Contents))
	if err == nil || !strings.Contains(err.Error(), "expected 2, got 1") {
		t.Fatalf("assert.equal(1, 2) = %v, want an AssertionError", err)
	}
}
