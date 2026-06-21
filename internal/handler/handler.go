package handler

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"zalo-bot/internal/session"

	"github.com/getsentry/sentry-go"
	zago "github.com/tranhaonguyendev/za-go"
)

type Handler struct {
	mu     sync.RWMutex
	api    *zago.ZaloAPI
	store  *session.Stone
	secret string
}

func New(store *session.Stone, secret string) (*Handler, error) {
	h := &Handler{store: store, secret: secret}
	if err := h.loginFromRedis(context.Background()); err != nil {
		log.Println("Unable to log in to Zalo:", err)
	}
	return h, nil
}

func (h *Handler) loginFromRedis(ctx context.Context) error {
	cookie, imei, err := h.store.GetSession(ctx)
	if err != nil || cookie == "" {
		return fmt.Errorf("no session Redis")
	}
	if imei == "" {
		_ = h.store.ClearSession(ctx)
		return fmt.Errorf("no IMEI Redis")
	}
	cookies := cookieStringToMap(cookie)
	api, err := zago.Zalo("", "", imei, cookies, "", true, 0)
	if err != nil {
		_ = h.store.ClearSession(ctx)
		return err
	}
	if !api.IsLoggedIn() {
		_ = h.store.ClearSession(ctx)
		return fmt.Errorf("session Redis has expired")
	}
	if _, err := api.FetchAccountInfo(); err != nil {
		log.Println("FetchAccountInfo warn:", err)
	}
	h.mu.Lock()
	h.api = api
	h.mu.Unlock()
	log.Println("Restore session Redis ok")
	return nil
}

func (h *Handler) isLoggedIn() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.api != nil && h.api.IsLoggedIn()
}

func (h *Handler) StartDailyLoginCheck() {
	ticker := time.NewTicker(24 * time.Hour)
	go func() {
		defer ticker.Stop()
		for range ticker.C {
			if h.isLoggedIn() {
				continue
			}
			sentry.CaptureException(fmt.Errorf("zalo session lost"))
			_ = h.store.ClearSession(context.Background())
			h.mu.Lock()
			h.api = nil
			h.mu.Unlock()
		}
	}()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func generateIMEI() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func cookieStringToMap(raw string) map[string]string {
	result := map[string]string{}
	for _, part := range strings.Split(raw, ";") {
		part = strings.TrimSpace(part)
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			result[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	return result
}

func cookieMapToString(m map[string]string) string {
	parts := []string{}
	for k, v := range m {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, ";")
}

func saveTempFile(r *http.Request) (string, func(), error) {
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		return "", nil, err
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return "", nil, err
	}
	defer file.Close()
	tmpPath := filepath.Join(os.TempDir(), header.Filename)
	out, err := os.Create(tmpPath)
	if err != nil {
		return "", nil, err
	}
	io.Copy(out, file)
	out.Close()
	return tmpPath, func() { os.Remove(tmpPath) }, nil
}

func (h *Handler) resolveUID(phone string) (string, error) {
	h.mu.RLock()
	api := h.api
	h.mu.RUnlock()
	user, err := api.FetchPhoneNumber(phone, "vi")
	if err != nil || user == nil {
		return "", fmt.Errorf("user not found")
	}
	for _, key := range []string{"userId", "uid", "id", "accId"} {
		if v, ok := user.ToMap()[key]; ok && v != nil {
			s := strings.TrimSpace(fmt.Sprintf("%v", v))
			if s != "" && s != "<nil>" && s != "0" {
				return s, nil
			}
		}
	}
	return "", fmt.Errorf("Unable to retrieve userId: %v", user.ToMap())
}
