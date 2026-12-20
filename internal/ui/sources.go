package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/EasyTidy/MeowFlix/pkg/scrape"
	"github.com/EasyTidy/MeowFlix/pkg/source"
)

func (h *handler) sourceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/local/sources", h.sourceList)
	mux.HandleFunc("POST /api/local/sources", h.sourceSave)
	mux.HandleFunc("PUT /api/local/sources/{id}", h.sourceSave)
	mux.HandleFunc("DELETE /api/local/sources/{id}", h.sourceDelete)
	mux.HandleFunc("POST /api/local/sources/test", h.sourceTest)
	mux.HandleFunc("POST /api/local/sources/import-existing", h.sourceImportExisting)
	mux.HandleFunc("GET /api/local/sources/discover", h.sourceDiscover)
	mux.HandleFunc("GET /api/local/sources/managed-openlist", h.openListManagedStatus)
	mux.HandleFunc("POST /api/local/sources/managed-openlist/start", h.openListManagedStart)
	mux.HandleFunc("POST /api/local/sources/managed-openlist/stop", h.openListManagedStop)
	mux.HandleFunc("GET /api/local/sources/{id}/browse", h.sourceBrowse)
	mux.HandleFunc("POST /api/local/sources/{id}/test", h.sourceTestStored)
	mux.HandleFunc("POST /api/local/sources/{id}/stream-token", h.sourceStreamToken)
	mux.HandleFunc("GET /api/stream/{token}", h.sourceStream)
}

func maskSources(rows []scrape.MediaSourceRow) []scrape.MediaSourceRow {
	out := make([]scrape.MediaSourceRow, len(rows))
	for i, r := range rows {
		r.SecretJSON = ""
		out[i] = r
	}
	return out
}

func (h *handler) sourceList(w http.ResponseWriter, r *http.Request) {
	rows, err := h.b.MediaSources()
	if err != nil {
		writeErr(w, r, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sources": maskSources(rows)})
}

func (h *handler) sourceSave(w http.ResponseWriter, r *http.Request) {
	var row scrape.MediaSourceRow
	if err := json.NewDecoder(r.Body).Decode(&row); err != nil {
		writeErr(w, r, http.StatusBadRequest, fmt.Errorf("invalid request: %w", err))
		return
	}
	if r.PathValue("id") != "" {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, r, http.StatusBadRequest, errInvalidID)
			return
		}
		row.ID = id
	}
	if row.Kind == "" || row.Name == "" {
		writeErr(w, r, http.StatusBadRequest, fmt.Errorf("kind and name are required"))
		return
	}
	id, err := h.b.SaveMediaSource(row)
	if err != nil {
		writeErr(w, r, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"id": id})
}

func (h *handler) sourceDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, r, http.StatusBadRequest, errInvalidID)
		return
	}
	if err := h.b.DeleteMediaSource(id); err != nil {
		writeErr(w, r, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) sourceTest(w http.ResponseWriter, r *http.Request) {
	var row scrape.MediaSourceRow
	if err := json.NewDecoder(r.Body).Decode(&row); err != nil {
		writeErr(w, r, http.StatusBadRequest, fmt.Errorf("invalid request: %w", err))
		return
	}
	if err := h.b.TestMediaSource(r.Context(), row); err != nil {
		writeErr(w, r, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) sourceStream(w http.ResponseWriter, r *http.Request) {
	h.b.ServeSourceStream(w, r, r.PathValue("token"))
}

func (h *handler) sourceBrowse(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, r, http.StatusBadRequest, errInvalidID)
		return
	}
	path := r.URL.Query().Get("path")
	entries, err := h.b.BrowseMediaSource(r.Context(), id, path)
	if err != nil {
		writeErr(w, r, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": nonNil(entries)})
}

func (h *handler) sourceTestStored(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, r, http.StatusBadRequest, errInvalidID)
		return
	}
	if err := h.b.TestMediaSourceByID(r.Context(), id); err != nil {
		writeErr(w, r, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *handler) sourceStreamToken(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeErr(w, r, http.StatusBadRequest, errInvalidID)
		return
	}
	var req struct {
		Path       string `json:"path"`
		TTLSeconds int    `json:"ttl_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Path == "" {
		writeErr(w, r, http.StatusBadRequest, fmt.Errorf("path is required"))
		return
	}
	token, err := h.b.SourceStreamToken(id, req.Path, req.TTLSeconds)
	if err != nil {
		writeErr(w, r, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": token, "url": "/api/stream/" + token})
}

func (h *handler) sourceImportExisting(w http.ResponseWriter, r *http.Request) {
	n, err := h.b.ImportExistingSources()
	if err != nil {
		writeErr(w, r, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"imported": n})
}

func (h *handler) sourceDiscover(w http.ResponseWriter, r *http.Request) {
	if d, ok := h.b.(interface {
		DiscoverSources(context.Context) ([]source.Discovered, error)
	}); ok {
		items, err := d.DiscoverSources(r.Context())
		if err != nil {
			writeErr(w, r, http.StatusServiceUnavailable, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": nonNil(items)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": []source.Discovered{}})
}

// ManagedOpenListStatus is the UI-facing state of the managed OpenList sidecar.
type ManagedOpenListStatus struct {
	Installed   bool   `json:"installed"`
	Running     bool   `json:"running"`
	Downloading bool   `json:"downloading,omitempty"`
	Percent     int    `json:"percent,omitempty"`
	URL         string `json:"url,omitempty"`
	Password    string `json:"password,omitempty"`
	DataDir     string `json:"data_dir,omitempty"`
}

func (h *handler) openListManagedStatus(w http.ResponseWriter, r *http.Request) {
	if d, ok := h.b.(interface {
		ManagedOpenListStatus() ManagedOpenListStatus
	}); ok {
		writeJSON(w, http.StatusOK, d.ManagedOpenListStatus())
		return
	}
	writeJSON(w, http.StatusOK, ManagedOpenListStatus{})
}

func (h *handler) openListManagedStart(w http.ResponseWriter, r *http.Request) {
	d, ok := h.b.(interface {
		StartManagedOpenList(context.Context) (ManagedOpenListStatus, error)
	})
	if !ok {
		writeErr(w, r, http.StatusNotImplemented, errors.New("managed OpenList not available"))
		return
	}
	st, err := d.StartManagedOpenList(r.Context())
	if err != nil {
		writeErr(w, r, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) openListManagedStop(w http.ResponseWriter, r *http.Request) {
	if d, ok := h.b.(interface{ StopManagedOpenList() }); ok {
		d.StopManagedOpenList()
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
