package handler

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/getsentry/sentry-go"
	zago "github.com/tranhaonguyendev/za-go"
)

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{
		"ok":       true,
		"loggedIn": h.isLoggedIn(),
		"listening": func() bool {
			h.mu.RLock()
			defer h.mu.RUnlock()
			return h.api != nil && h.api.IsListening()
		}(),
	})
}

func (h *Handler) LoginQR(w http.ResponseWriter, r *http.Request) {
	if h.isLoggedIn() {
		writeJSON(w, 200, map[string]any{"ok": true, "loggedIn": true})
		return
	}
	api, err := zago.Zalo("", "", "", nil, "", false, 0)
	if err != nil {

		sentry.CaptureException(err)
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	qr, err := api.AuthQRCode()
	if err != nil {
		sentry.CaptureException(err)
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	h.mu.Lock()
	h.api = api
	h.mu.Unlock()

	go func() {
		cookies, err := api.WaitQRCodeConfirm(qr, 120, 5*time.Second)
		if err != nil || len(cookies) == 0 {
			sentry.CaptureException(fmt.Errorf("qr confirm failed: %w", err))
			return
		}
		imei := generateIMEI()
		api.SetSession(cookies)
		_ = h.store.SaveSession(r.Context(), cookieMapToString(cookies), imei)
	}()

	writeJSON(w, 200, map[string]any{
		"ok":    true,
		"image": base64.StdEncoding.EncodeToString(qr.ImageBytes),
		"token": qr.Token,
	})
}

func (h *Handler) LoginQRPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("force") == "1" {
		_ = h.store.ClearSession(r.Context())
		h.mu.Lock()
		h.api = nil
		h.mu.Unlock()
	}
	if h.isLoggedIn() {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body>
			<p> logged</p>
			<a href="/login-qr/page?force=1">Log in with a different account/a>
		</body></html>`)
		return
	}
	imei := generateIMEI()
	api, err := zago.Zalo("", "", imei, nil, "", false, 0)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	qr, err := api.AuthQRCode()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	h.mu.Lock()
	h.api = api
	h.mu.Unlock()

	go func() {
		log.Println("Waiting for QR code scan...")
		cookies, err := api.WaitQRCodeConfirm(qr, 120, 3*time.Second)
		if err != nil || len(cookies) == 0 {
			log.Println("QR confirm error:", err)
			sentry.CaptureException(fmt.Errorf("qr confirm failed: %w", err))
			return
		}
		newApi, err := zago.Zalo("", "", imei, cookies, "", true, 0)
		if err != nil || !newApi.IsLoggedIn() {
			log.Println("Re-init failed:", err)
			return
		}
		if _, err := newApi.FetchAccountInfo(); err != nil {
			log.Println("FetchAccountInfo warn:", err)
		}

		// Dùng context.Background() thay r.Context()
		// vì request HTTP đã kết thúc trước khi goroutine này chạy xong
		ctx := context.Background()
		_ = h.store.ClearSession(ctx)
		if err := h.store.SaveSession(ctx, cookieMapToString(cookies), imei); err != nil {
			log.Println("SaveSession error:", err)
			sentry.CaptureException(fmt.Errorf("save session failed: %w", err))
			return
		}

		h.mu.Lock()
		h.api = newApi
		h.mu.Unlock()
		log.Println("QR login ok, saved to Redis")
	}()
	b64 := base64.StdEncoding.EncodeToString(qr.ImageBytes)
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `<html><body>
		<img src="data:image/png;base64,%s"/>
		<p> scan QR...</p>
	</body></html>`, b64)
}
