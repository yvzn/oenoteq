package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// ExportDatabase streams the whole cellar as one SQLite file download. The
// copy is made with VACUUM INTO into a throwaway directory, which is removed
// once the response has been sent.
func (h *Handler) ExportDatabase(w http.ResponseWriter, r *http.Request) {
	dir, err := os.MkdirTemp("", "cellar-export-")
	if err != nil {
		writeError(w, http.StatusInternalServerError, dbErrorCode(err))
		return
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "cellar.db")
	if err := h.db.ExportTo(r.Context(), path); err != nil {
		writeError(w, http.StatusInternalServerError, dbErrorCode(err))
		return
	}

	file, err := os.Open(path)
	if err != nil {
		writeError(w, http.StatusInternalServerError, dbErrorCode(err))
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, dbErrorCode(err))
		return
	}

	name := "cellar-" + time.Now().UTC().Format("2006-01-02") + ".db"
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, name, info.ModTime(), file)
}
