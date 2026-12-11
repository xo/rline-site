// Command ogimage makes public/og.png, the image of a link preview of the
// site (D11). It is 1200 by 630 pixels: the word rline, the line "Pure-Go
// readline", and the last frame of the recording of the SQL example, as the
// player of the site draws it with ghostty-web. Nothing in it is drawn by
// hand.
//
// It serves dist/, opens the home page in a headless Chrome, loads the
// player, copies the canvas of the terminal into a page of its own, and
// takes a screenshot of that page. Build the site first. Run it in the
// folder test/:
//
//	go run ./cmd/ogimage
//
// RLINE_SITE_CHROME names Chrome when it is not on the path.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ogimage:", err)
		os.Exit(1)
	}
}

// layoutJS replaces the page with the image: the canvas of the first player,
// as a PNG, beside the name and the line. It uses the fonts of the system
// only, so that the image loads nothing.
const layoutJS = `(() => {
	const canvas = document.querySelector("figure.rl-cast[data-cast] canvas");
	const shot = canvas.toDataURL("image/png");
	document.documentElement.innerHTML = "";
	const body = document.body || document.documentElement.appendChild(document.createElement("body"));
	body.style.cssText = "margin:0;width:1200px;height:630px;overflow:hidden;background:#14161b;" +
		"display:flex;flex-direction:column;align-items:center;justify-content:center;gap:22px;" +
		"font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,'DejaVu Sans Mono',monospace;color:#e6e6e6";
	const title = document.createElement("div");
	title.textContent = "rline";
	title.style.cssText = "font-size:76px;font-weight:700;color:#3fcf7a;line-height:1";
	const line = document.createElement("div");
	line.textContent = "Pure-Go readline";
	line.style.cssText = "font-size:30px;color:#c8ccd4;line-height:1";
	const frame = document.createElement("div");
	frame.style.cssText = "background:#1b1d23;border:1px solid #3a3f4b;border-radius:10px;overflow:hidden;" +
		"box-shadow:0 12px 32px rgb(0 0 0 / 40%)";
	const bar = document.createElement("div");
	bar.style.cssText = "height:26px;background:#2c313a;display:flex;align-items:center;gap:7px;padding:0 10px";
	for (const c of ["#ff5f57", "#febc2e", "#28c840"]) {
		const dot = document.createElement("i");
		dot.style.cssText = "width:11px;height:11px;border-radius:50%;background:" + c;
		bar.append(dot);
	}
	const img = document.createElement("img");
	img.src = shot;
	img.style.cssText = "display:block;height:380px;padding:10px 14px";
	frame.append(bar, img);
	body.append(title, line, frame);
	return new Promise((resolve) => (img.complete ? resolve(true) : (img.onload = () => resolve(true))));
})()`

func run() error {
	dist := filepath.Join("..", "dist")
	if _, err := os.Stat(filepath.Join(dist, "index.html")); err != nil {
		return fmt.Errorf("the site is not built, run pnpm run build: %w", err)
	}
	chrome := os.Getenv("RLINE_SITE_CHROME")
	if chrome == "" {
		for _, name := range []string{"google-chrome-stable", "google-chrome", "chromium", "chromium-browser", "chrome"} {
			if p, err := exec.LookPath(name); err == nil {
				chrome = p
				break
			}
		}
	}
	if chrome == "" {
		return errors.New("no Chrome is on the path, and RLINE_SITE_CHROME is not set")
	}
	srv := httptest.NewServer(http.FileServer(http.Dir(dist)))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chrome))
	ctx, cancel = chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()
	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()

	err := chromedp.Do(ctx,
		// The page is 1200 by 630 pixels, at a pixel ratio of 1, so that
		// the screenshot is the size of the image.
		chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
			_, err := cdp.Call(ctx, t, emulation.SetDeviceMetricsOverride, emulation.SetDeviceMetricsOverrideParams{
				Width: 1200, Height: 630, DeviceScaleFactor: 1,
			})
			return err
		}),
		chromedp.Navigate(srv.URL+"/"),
	)
	if err != nil {
		return fmt.Errorf("opening the home page: %w", err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](
		`(async () => {
			// The page loads the player after it loads.
			for (let i = 0; i < 200 && window.rlCasts === undefined; i++) await new Promise((r) => setTimeout(r, 50));
			await rlCasts.players[0].load();
			return rlCasts.players[0].state === "poster";
		})()`,
		chromedp.EvalAwaitPromise)); err != nil {
		return fmt.Errorf("loading the player: %w", err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Evaluate[bool](layoutJS, chromedp.EvalAwaitPromise)); err != nil {
		return fmt.Errorf("laying out the image: %w", err)
	}
	png, err := chromedp.Run(ctx, chromedp.CaptureScreenshot())
	if err != nil {
		return fmt.Errorf("taking the screenshot: %w", err)
	}
	out := filepath.Join("..", "public", "og.png")
	if err := os.WriteFile(out, png, 0o644); err != nil {
		return fmt.Errorf("writing the image: %w", err)
	}
	fmt.Printf("wrote %s, %d bytes\n", out, len(png))
	return nil
}
