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

	dispatchKey := func(typ, code string) {
		eval(fmt.Sprintf("window.dispatchEvent(new KeyboardEvent(%q, { code: %q, bubbles: true, cancelable: true }))", typ, code))
	}

	if _, err := chromedp.Run(ctx, chromedp.EmulateViewport(1024, 860)); err != nil {
		t.Fatalf("viewport: %v", err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Navigate(url)); err != nil {
		t.Fatalf("navigate: %v", err)
	}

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

	// Let title screen render briefly, then press Enter to start gameplay!
	time.Sleep(350 * time.Millisecond)
	dispatchKey("keydown", "Enter")
	time.Sleep(150 * time.Millisecond)
	dispatchKey("keyup", "Enter")
	time.Sleep(250 * time.Millisecond)
	shotSpawn := capture("01-spawn.png")

	// 2. Hold ArrowRight for ~600ms (~36 frames) -> smooth walk & 2D scroll (zero warping!)
	dispatchKey("keydown", "ArrowRight")
	time.Sleep(600 * time.Millisecond)
	dispatchKey("keyup", "ArrowRight")
	time.Sleep(120 * time.Millisecond)
	shotWalk := capture("02-walk-right.png")
	if bytes.Equal(shotSpawn, shotWalk) {
		t.Errorf("01-spawn.png and 02-walk-right.png are identical — ArrowRight did not move/scroll")
	}

	// 3. Hold ArrowUp + press Space (Jump) -> capture mid-jump with ground shadow separation!
	dispatchKey("keydown", "ArrowUp")
	time.Sleep(350 * time.Millisecond)
	dispatchKey("keydown", "Space")
	time.Sleep(160 * time.Millisecond)
	shotJump := capture("03-jump-hill.png")
	dispatchKey("keyup", "Space")
	dispatchKey("keyup", "ArrowUp")
	time.Sleep(350 * time.Millisecond)
	if bytes.Equal(shotWalk, shotJump) {
		t.Errorf("02-walk-right.png and 03-jump-hill.png are identical")
	}

	// 4. Rotate 3D camera with KeyE (4 steps = 90 deg) -> island rotates around Billy!
	dispatchKey("keydown", "KeyE")
	time.Sleep(500 * time.Millisecond)
	dispatchKey("keyup", "KeyE")
	time.Sleep(200 * time.Millisecond)
	shotRot := capture("04-camera-rotated.png")
	if bytes.Equal(shotJump, shotRot) {
		t.Errorf("03-jump-hill.png and 04-camera-rotated.png are identical — camera did not rotate")
	}

	// 5. Swing Frying Pan (KeyX) + walk to show active gameplay (05-gameplay.png)
	dispatchKey("keydown", "ArrowLeft")
	dispatchKey("keydown", "KeyX")
	time.Sleep(100 * time.Millisecond)
	shotPlay := capture("05-gameplay.png")
	dispatchKey("keyup", "KeyX")
	dispatchKey("keyup", "ArrowLeft")
	if bytes.Equal(shotRot, shotPlay) {
		t.Errorf("04-camera-rotated.png and 05-gameplay.png are identical")
	}

	// 6. Mobile 390x844 viewport with touch gamepad
	if _, err := chromedp.Run(ctx, chromedp.EmulateViewport(390, 844, chromedp.EmulateScale(2), chromedp.EmulateMobile)); err != nil {
		t.Fatalf("mobile viewport: %v", err)
	}
	time.Sleep(300 * time.Millisecond)
	capture("06-mobile.png")

	mu.Lock()
	defer mu.Unlock()
	if len(jsErrors) > 0 {
		t.Fatalf("browser JS/console errors: %v", jsErrors)
	}
}
