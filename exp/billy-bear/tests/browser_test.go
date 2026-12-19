package tests

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

func TestBrowserEmulator(t *testing.T) {
	distDir := filepath.Join("..", "dist")
	if _, err := os.Stat(filepath.Join(distDir, "billy-bear.nes")); err != nil {
		t.Skipf("dist/ not built yet (%v); run 'go tool task build' first", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	srv := &http.Server{Handler: http.FileServer(http.Dir(distDir))}
	go srv.Serve(ln)
	defer srv.Close()

	url := fmt.Sprintf("http://%s/", ln.Addr().String())
	shotDir := os.Getenv("BILLY_SCREENSHOT_DIR")
	if shotDir != "" {
		if err := os.MkdirAll(shotDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", shotDir, err)
		}
	}

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.Flag("use-gl", "angle"),
		chromedp.Flag("use-angle", "swiftshader"),
		chromedp.Flag("enable-unsafe-swiftshader", true),
		chromedp.Flag("autoplay-policy", "no-user-gesture-required"),
	)
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()

	var mu sync.Mutex
	var jsErrors []string
	listen := func(ev any) {
		mu.Lock()
		defer mu.Unlock()
		switch e := ev.(type) {
		case *runtime.EventExceptionThrown:
			jsErrors = append(jsErrors, e.ExceptionDetails.Text)
		case *runtime.EventConsoleAPICalled:
			if e.Type == runtime.ConsoleAPICalledTypeError {
				var parts []string
				for _, arg := range e.Args {
					parts = append(parts, string(arg.Value))
				}
				jsErrors = append(jsErrors, "console.error: "+strings.Join(parts, " "))
			}
		}
	}

	ctx, cancel := chromedp.NewContext(allocCtx, chromedp.WithListener(listen))
	defer cancel()
	ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
	defer cancelTimeout()

	capture := func(name string) []byte {
		png, err := chromedp.Run(ctx, chromedp.CaptureScreenshot())
		if err != nil {
			t.Fatalf("screenshot %s: %v", name, err)
		}
		if shotDir != "" {
			if err := os.WriteFile(filepath.Join(shotDir, name), png, 0o644); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		}
		return png
	}

	eval := func(js string) {
		if _, err := chromedp.Run(ctx, chromedp.Evaluate[any](js)); err != nil {
			t.Fatalf("eval %q: %v", js, err)
		}
	}

	// Desktop 1024x860 viewport
	if _, err := chromedp.Run(ctx, chromedp.EmulateViewport(1024, 860)); err != nil {
		t.Fatalf("viewport: %v", err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Navigate(url)); err != nil {
		t.Fatalf("navigate: %v", err)
	}

	// Wait for em-fceux + ROM boot
	ready := false
	for i := 0; i < 80; i++ {
		ok, err := chromedp.Run(ctx, chromedp.Evaluate[bool]("Boolean(window.__billyBear && window.__billyBear.ready)"))
		if err == nil && ok {
			ready = true
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if !ready {
		t.Fatalf("emulator did not become ready in time (errors: %v)", jsErrors)
	}

	// Let title screen render & orbit briefly
	time.Sleep(700 * time.Millisecond)
	shotTitle := capture("title.png")

	// Press START to enter Honeycomb Island gameplay
	eval("window.__billyBear.press('START')")
	time.Sleep(200 * time.Millisecond)
	eval("window.__billyBear.release('START')")
	time.Sleep(500 * time.Millisecond)
	shotView1 := capture("island-view1.png")

	if bytes.Equal(shotTitle, shotView1) {
		t.Errorf("title.png and island-view1.png are identical — START did not enter gameplay")
	}

	// Rotate 3D camera CW ~8 steps (~90 degrees) and move/jump/swing Billy!
	eval("window.__billyBear.press('CAM_CW')")
	time.Sleep(850 * time.Millisecond)
	eval("window.__billyBear.release('CAM_CW')")

	// Walk right & forward, jump + swing frying pan
	eval("window.__billyBear.press('RIGHT'); window.__billyBear.press('UP')")
	time.Sleep(450 * time.Millisecond)
	eval("window.__billyBear.release('RIGHT'); window.__billyBear.release('UP')")
	eval("window.__billyBear.press('A'); window.__billyBear.press('B')")
	time.Sleep(180 * time.Millisecond)
	eval("window.__billyBear.release('A'); window.__billyBear.release('B')")
	time.Sleep(150 * time.Millisecond)
	shotView2 := capture("island-view2.png")

	if bytes.Equal(shotView1, shotView2) {
		t.Errorf("island-view1.png and island-view2.png are identical — camera rotation/movement did not change view")
	}

	// Mobile 390x844 viewport with touch gamepad
	if _, err := chromedp.Run(ctx, chromedp.EmulateViewport(390, 844, chromedp.EmulateScale(2), chromedp.EmulateMobile)); err != nil {
		t.Fatalf("mobile viewport: %v", err)
	}
	time.Sleep(350 * time.Millisecond)
	capture("mobile.png")

	mu.Lock()
	defer mu.Unlock()
	if len(jsErrors) > 0 {
		t.Fatalf("browser JS/console errors: %v", jsErrors)
	}
}
