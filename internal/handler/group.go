package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/getsentry/sentry-go"
	zago "github.com/tranhaonguyendev/za-go"
)

type toMapper interface{ ToMap() map[string]any }

func (h *Handler) fetchGridInfoMap() (map[string]any, error) {
	h.mu.RLock()
	api := h.api
	h.mu.RUnlock()

	raw, err := api.FetchAllGroups()
	if err != nil {
		return nil, err
	}
	var groupMap map[string]any
	if g, ok := raw.(toMapper); ok {
		groupMap = g.ToMap()
	}
	gridVerMap, _ := groupMap["gridVerMap"].(map[string]any)
	ids := make([]string, 0, len(gridVerMap))
	for id := range gridVerMap {
		ids = append(ids, id)
	}
	infoRaw, err := api.FetchGroupInfo(ids...)
	if err != nil {
		return nil, err
	}
	var infoMap map[string]any
	if g, ok := infoRaw.(toMapper); ok {
		infoMap = g.ToMap()
	}
	gridInfoMap, _ := infoMap["gridInfoMap"].(map[string]any)
	return gridInfoMap, nil
}

func (h *Handler) GetGroups(w http.ResponseWriter, r *http.Request) {
	if !h.isLoggedIn() {
		writeJSON(w, 503, map[string]any{"error": "Not logged into Zalo"})
		return
	}
	h.mu.RLock()
	api := h.api
	h.mu.RUnlock()
	groups, err := api.FetchAllGroups()
	if err != nil {
		sentry.CaptureException(err)
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if g, ok := groups.(toMapper); ok {
		writeJSON(w, 200, g.ToMap())
	} else {
		writeJSON(w, 200, groups)
	}
}

func (h *Handler) GetGroupsRaw(w http.ResponseWriter, r *http.Request) {
	if !h.isLoggedIn() {
		writeJSON(w, 503, map[string]any{"error": "Not logged into Zalo"})
		return
	}
	h.mu.RLock()
	api := h.api
	h.mu.RUnlock()
	groups, err := api.FetchAllGroups()
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, groups)
}

func (h *Handler) GetGroupsWithInfo(w http.ResponseWriter, r *http.Request) {
	if !h.isLoggedIn() {
		writeJSON(w, 503, map[string]any{"error": "Not logged into Zalo"})
		return
	}
	gridInfoMap, err := h.fetchGridInfoMap()
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, gridInfoMap)
}

func (h *Handler) SearchGroups(w http.ResponseWriter, r *http.Request) {
	if !h.isLoggedIn() {
		writeJSON(w, 503, map[string]any{"error": "Not logged into Zalo"})
		return
	}
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("name")))
	gridInfoMap, err := h.fetchGridInfoMap()
	if err != nil {
		sentry.CaptureException(err)
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if query == "" {
		writeJSON(w, 200, map[string]any{"query": query, "result": gridInfoMap})
		return
	}
	matched := map[string]any{}
	for id, v := range gridInfoMap {
		info, ok := v.(map[string]any)
		if !ok {
			continue
		}
		if strings.Contains(strings.ToLower(fmt.Sprintf("%v", info["name"])), query) {
			matched[id] = info
		}
	}
	writeJSON(w, 200, map[string]any{"query": query, "result": matched})
}

func (h *Handler) SendTextToGroup(w http.ResponseWriter, r *http.Request) {
	var groupID, text string
	if strings.Contains(r.Header.Get("Content-Type"), "application/json") {
		var body struct {
			GroupID string `json:"groupId"`
			Text    string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		groupID, text = body.GroupID, body.Text
	} else {
		groupID = r.FormValue("groupId")
		text = r.FormValue("text")
	}
	if groupID == "" || text == "" {
		writeJSON(w, 400, map[string]any{"error": "groupId and text not found"})
		return
	}
	if !h.isLoggedIn() {
		writeJSON(w, 503, map[string]any{"error": "Not logged into Zalo"})
		return
	}
	h.mu.RLock()
	api := h.api
	h.mu.RUnlock()
	result, err := api.SendMessage(zago.Message{Text: text}, groupID, zago.ThreadTypeGROUP)
	if err != nil {
		sentry.CaptureException(err)
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "result": result})
}

func (h *Handler) SendImageToGroup(w http.ResponseWriter, r *http.Request) {
	if !h.isLoggedIn() {
		writeJSON(w, 503, map[string]any{"error": "Not logged into Zalo"})
		return
	}
	groupID := r.FormValue("groupId")
	caption := r.FormValue("caption")
	if groupID == "" {
		writeJSON(w, 400, map[string]any{"error": "groupId not found"})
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
	result, err := api.SendLocalImage(tmpPath, groupID, zago.ThreadTypeGROUP, 0, 0, &zago.Message{Text: caption}, nil, 0)
	if err != nil {
		sentry.CaptureException(err)
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "groupId": groupID, "result": result})
}
