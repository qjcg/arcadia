package tests

import (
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

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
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

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoSandbox,
		chromedp.Flag("disable-gpu", true),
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
	ctx, cancelTimeout := context.WithTimeout(ctx, 45*time.Second)
	defer cancelTimeout()

	saveShot := func(name string) {
		if shotDir == "" {
			return
		}
		png, err := chromedp.Run(ctx, chromedp.CaptureScreenshot())
		if err != nil {
			t.Fatalf("screenshot %s: %v", name, err)
		}
		if err := os.MkdirAll(shotDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", shotDir, err)
		}
		if err := os.WriteFile(filepath.Join(shotDir, name), png, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	canvasHash := func() string {
		js := "(() => {" +
			"const c = document.getElementById('nes-screen');" +
			"const d = c.getContext('2d').getImageData(0, 0, c.width, c.height).data;" +
			"let nonZero = 0, sum = 0;" +
			"for (let i = 0; i < d.length; i += 16) {" +
			"  const v = d[i] + d[i+1] + d[i+2];" +
			"  if (v > 0) nonZero++;" +
			"  sum = (sum * 31 + v) >>> 0;" +
			"}" +
			"return nonZero + ':' + sum.toString(16);" +
			"})()"
		h, err := chromedp.Run(ctx, chromedp.Evaluate[string](js))
		if err != nil {
			t.Fatalf("canvasHash: %v", err)
		}
		return h
	}

	keyAction := func(evType input.DispatchKeyEventType, key, code string) chromedp.Action[chromedp.Void] {
		return chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			_, err := cdp.Call(ctx, target, input.DispatchKeyEvent, input.DispatchKeyEventParams{
				Type: evType,
				Key:  key,
				Code: code,
			})
			return err
		})
	}

	pressKey := func(key, code string, hold time.Duration) {
		if err := chromedp.Do(ctx,
			keyAction(input.DispatchKeyEventTypeKeyDown, key, code),
			chromedp.Sleep(hold),
			keyAction(input.DispatchKeyEventTypeKeyUp, key, code),
		); err != nil {
			t.Fatalf("pressKey %s: %v", code, err)
		}
	}

	// 1. Desktop title screen
	if err := chromedp.Do(ctx,
		chromedp.EmulateViewport(1024, 820),
		chromedp.Navigate(url),
		chromedp.WaitVisible("#nes-screen"),
		chromedp.Sleep(1100*time.Millisecond),
	); err != nil {
		t.Fatalf("load page: %v", err)
	}

	titleHash := canvasHash()
	t.Logf("title canvas hash: %s", titleHash)
	if strings.HasPrefix(titleHash, "0:") {
		st, _ := chromedp.Run(ctx, chromedp.Evaluate[string]("document.getElementById('status-banner')?.textContent || ''"))
		t.Fatalf("title screen canvas is blank! status=%q jsErrors=%v", st, jsErrors)
	}
	saveShot("title.png")

	// 2. Press Enter (Start) to begin Stage 1: Trailhead Woods
	pressKey("Enter", "Enter", 150*time.Millisecond)
	if err := chromedp.Do(ctx, chromedp.Sleep(500*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	// Walk right a bit to scroll into Trailhead Woods
	pressKey("ArrowRight", "ArrowRight", 700*time.Millisecond)
	if err := chromedp.Do(ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatal(err)
	}

	playHash := canvasHash()
	t.Logf("gameplay canvas hash: %s", playHash)
	if playHash == titleHash {
		t.Fatal("pressing Start did not transition from title screen to gameplay!")
	}
	saveShot("gameplay.png")

	// 3. Action shot: jump + swing cast-iron frying pan!
	if err := chromedp.Do(ctx,
		keyAction(input.DispatchKeyEventTypeKeyDown, "z", "KeyZ"),
		keyAction(input.DispatchKeyEventTypeKeyDown, "x", "KeyX"),
		chromedp.Sleep(140*time.Millisecond),
	); err != nil {
		t.Fatal(err)
	}
	actionHash := canvasHash()
	t.Logf("action canvas hash: %s", actionHash)
	saveShot("action.png")

	if err := chromedp.Do(ctx,
		keyAction(input.DispatchKeyEventTypeKeyUp, "z", "KeyZ"),
		keyAction(input.DispatchKeyEventTypeKeyUp, "x", "KeyX"),
	); err != nil {
		t.Fatal(err)
	}

	// 4. Mobile viewport (390x844) showing NES screen + touch controls
	if err := chromedp.Do(ctx,
		chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
			_, err := cdp.Call(ctx, target, emulation.SetDeviceMetricsOverride, emulation.SetDeviceMetricsOverrideParams{
				Width:             390,
				Height:            844,
				DeviceScaleFactor: 2,
				Mobile:            true,
			})
			return err
		}),
		chromedp.Sleep(300*time.Millisecond),
	); err != nil {
		t.Fatal(err)
	}
	saveShot("mobile.png")

	mu.Lock()
	defer mu.Unlock()
	if len(jsErrors) > 0 {
		t.Fatalf("browser JS errors: %v", jsErrors)
	}
}
