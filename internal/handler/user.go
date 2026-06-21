package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/getsentry/sentry-go"
	zago "github.com/tranhaonguyendev/za-go"
)

func (h *Handler) SendTextToUser(w http.ResponseWriter, r *http.Request) {
	var phone, text string
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		var body struct {
			Phone string `json:"phone"`
			Text  string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		phone, text = body.Phone, body.Text
	} else {
		phone = r.FormValue("phone")
		text = r.FormValue("text")
	}
	if phone == "" || text == "" {
		writeJSON(w, 400, map[string]any{"error": "phone and text not found"})
		return
	}
	if !h.isLoggedIn() {
		writeJSON(w, 503, map[string]any{"error": "Not logged into Zalo"})
		return
	}
	uid, err := h.resolveUID(phone)
	if err != nil {
		writeJSON(w, 404, map[string]any{"error": err.Error()})
		return
	}
	h.mu.RLock()
	api := h.api
	h.mu.RUnlock()
	result, err := api.SendMessage(zago.Message{Text: text}, uid, zago.ThreadTypeUSER)
	if err != nil {
		sentry.CaptureException(err)
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "uid": uid, "result": result})
}

func (h *Handler) SendImageToUser(w http.ResponseWriter, r *http.Request) {
	if !h.isLoggedIn() {
		writeJSON(w, 503, map[string]any{"error": "Not logged into Zalo"})
		return
	}
	phone := r.FormValue("phone")
	caption := r.FormValue("caption")
	if phone == "" {
		writeJSON(w, 400, map[string]any{"error": "phone not  found"})
		return
	}
	uid, err := h.resolveUID(phone)
	if err != nil {
		writeJSON(w, 404, map[string]any{"error": err.Error()})
		return
	}
	tmpPath, cleanup, err := saveTempFile(r)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	defer cleanup()
	h.mu.RLock()
	api := h.api
	h.mu.RUnlock()
	result, err := api.SendLocalImage(tmpPath, uid, zago.ThreadTypeUSER, 0, 0, &zago.Message{Text: caption}, nil, 0)
	if err != nil {
		sentry.CaptureException(err)
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "phone": phone, "uid": uid, "result": result})
}
