package server

import (
	"bytes"
	"context"
	"github.com/ymorningstar/omnivault/internal/storage"
	"github.com/ymorningstar/omnivault/internal/vault"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T) (*Server, *httptest.Server) {
	t.Helper()
	dir := t.TempDir()
	svc, err := vault.NewService(filepath.Join(dir, "index.json"), "test-passphrase", []storage.Driver{storage.Local{Root: filepath.Join(dir, "shards")}})
	if err != nil {
		t.Fatal(err)
	}
	app := &Server{Service: svc, PIN: "", Secret: "test"}
	ts := httptest.NewServer(app.Handler())
	t.Cleanup(ts.Close)
	return app, ts
}
func upload(t *testing.T, ts *httptest.Server, name string, body []byte) string {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile("file", name)
	part.Write(body)
	w.Close()
	resp, err := http.Post(ts.URL+"/api/upload?x=1", "multipart/form-data; boundary="+w.Boundary(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("upload %d", resp.StatusCode)
	}
	data, _ := io.ReadAll(resp.Body)
	return strings.Split(strings.Split(string(data), `"id":"`)[1], `"`)[0]
}
func TestUploadRangeAndIndex(t *testing.T) {
	_, ts := setup(t)
	payload := bytes.Repeat([]byte("0123456789"), 1000)
	id := upload(t, ts, "film.mp4", payload)
	resp, _ := http.Get(ts.URL + "/d/" + id)
	all, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(all, payload) {
		t.Fatalf("full read %d", len(all))
	}
	req, _ := http.NewRequest("GET", ts.URL+"/d/"+id, nil)
	req.Header.Set("Range", "bytes=100-199")
	resp, _ = http.DefaultClient.Do(req)
	if resp.StatusCode != 206 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	part, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(part, payload[100:200]) {
		t.Fatalf("range %q", part)
	}
	list, _ := http.Get(ts.URL + "/api/files")
	data, _ := io.ReadAll(list.Body)
	if !strings.Contains(string(data), `"count":1`) {
		t.Fatalf("list %s", data)
	}
}
func TestWebDAVRead(t *testing.T) {
	_, ts := setup(t)
	payload := []byte("hello webdav")
	upload(t, ts, "note.txt", payload)
	req, _ := http.NewRequest("GET", ts.URL+"/webdav/note.txt", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("webdav %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(body, payload) {
		t.Fatalf("body %q", body)
	}
	_ = os.Getenv("CI")
	_ = context.Background()
}
