package server

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ymorningstar/omnivault/internal/vault"
	"github.com/ymorningstar/omnivault/internal/webdavfs"
	"golang.org/x/net/webdav"
)

type Server struct {
	Service         *vault.Service
	PIN, Secret, UI string
}

func (s *Server) signed(expiry int64) string {
	mac := hmac.New(sha256.New, []byte(s.Secret))
	fmt.Fprintf(mac, "%d", expiry)
	return hex.EncodeToString(mac.Sum(nil)) + fmt.Sprintf(".%d", expiry)
}
func (s *Server) authorized(r *http.Request) bool {
	if s.PIN == "" {
		return true
	}
	cookie, err := r.Cookie("omnivault_session")
	if err != nil {
		return false
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 {
		return false
	}
	expiry, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > expiry {
		return false
	}
	return hmac.Equal([]byte(parts[0]), []byte(s.signed(expiry)[:64]))
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","drivers":%d,"version":"0.1.0"}`, len(s.Service.Drivers))
	})
	mux.HandleFunc("/api/unlock", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			PIN string `json:"pin"`
		}
		_ = decodeJSON(r, &body)
		if s.PIN != "" && body.PIN != s.PIN {
			http.Error(w, "wrong PIN", http.StatusUnauthorized)
			return
		}
		expiry := time.Now().Add(12 * time.Hour).Unix()
		http.SetCookie(w, &http.Cookie{Name: "omnivault_session", Value: s.signed(expiry), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 12 * 3600})
		w.Header().Set("content-type", "application/json")
		io.WriteString(w, `{"ok":true}`)
	})
	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			http.Error(w, "locked", 401)
			return
		}
		files := s.Service.Index.List()
		writeJSON(w, map[string]any{"files": files, "count": len(files)})
	})
	mux.HandleFunc("/api/upload", func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			http.Error(w, "locked", 401)
			return
		}
		if r.Method != "POST" {
			http.Error(w, "POST", 405)
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		defer file.Close()
		mimeType := header.Header.Get("Content-Type")
		if mimeType == "" {
			mimeType = mime.TypeByExtension(filepath.Ext(header.Filename))
		}
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
		entry, err := s.Service.Upload(r.Context(), header.Filename, mimeType, file)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, entry)
	})
	mux.HandleFunc("/d/", func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			http.Error(w, "locked", 401)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/d/")
		file, ok := s.Service.Index.Get(id)
		if !ok {
			http.NotFound(w, r)
			return
		}
		reader := vault.NewReader(r.Context(), s.Service, file)
		w.Header().Set("content-type", file.Mime)
		w.Header().Set("accept-ranges", "bytes")
		w.Header().Set("content-disposition", fmt.Sprintf("inline; filename=%q", file.Name))
		http.ServeContent(w, r, file.Name, file.Created, reader)
	})
	mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			http.Error(w, "locked", 401)
			return
		}
		files, chunks := s.Service.Index.Stats()
		writeJSON(w, map[string]any{"files": files, "chunks": chunks})
	})
	dav := &webdav.Handler{Prefix: "/webdav", FileSystem: &webdavfs.FS{Service: s.Service, Ctx: context.Background()}, LockSystem: webdav.NewMemLS()}
	mux.Handle("/webdav/", dav)
	if s.UI != "" {
		mux.Handle("/", http.FileServer(http.Dir(s.UI)))
	}
	return mux
}

func decodeJSON(r *http.Request, v any) error {
	data, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	return jsonUnmarshal(data, v)
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("content-type", "application/json")
	data, _ := jsonMarshal(v)
	w.Write(data)
}
