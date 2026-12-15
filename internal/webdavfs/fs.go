package webdavfs

import (
	"context"
	"io"
	"os"
	"path"
	"time"

	"github.com/ymorningstar/omnivault/internal/index"
	"github.com/ymorningstar/omnivault/internal/vault"
	"golang.org/x/net/webdav"
)

type FS struct {
	Service *vault.Service
	Ctx     context.Context
}

func (f *FS) find(name string) *index.File {
	clean := path.Clean("/" + name)
	for _, file := range f.Service.Index.List() {
		if path.Join("/", file.Name) == clean {
			return file
		}
	}
	return nil
}
func (f *FS) Mkdir(context.Context, string, os.FileMode) error { return os.ErrPermission }
func (f *FS) RemoveAll(context.Context, string) error          { return os.ErrPermission }
func (f *FS) Rename(context.Context, string, string) error     { return os.ErrPermission }
func (f *FS) Stat(_ context.Context, name string) (os.FileInfo, error) {
	if name == "/" {
		return dirInfo{}, nil
	}
	if file := f.find(name); file != nil {
		return fileInfo{file}, nil
	}
	return nil, os.ErrNotExist
}
func (f *FS) OpenFile(_ context.Context, name string, flag int, _ os.FileMode) (webdav.File, error) {
	if flag&(os.O_WRONLY|os.O_RDWR|os.O_CREATE|os.O_TRUNC) != 0 {
		return nil, os.ErrPermission
	}
	if name == "/" {
		return &dirFile{fs: f}, nil
	}
	file := f.find(name)
	if file == nil {
		return nil, os.ErrNotExist
	}
	return &readFile{file: file, reader: vault.NewReader(f.Ctx, f.Service, file)}, nil
}

type fileInfo struct{ file *index.File }

func (i fileInfo) Name() string       { return i.file.Name }
func (i fileInfo) Size() int64        { return i.file.Size }
func (i fileInfo) Mode() os.FileMode  { return 0o444 }
func (i fileInfo) ModTime() time.Time { return i.file.Created }
func (i fileInfo) IsDir() bool        { return false }
func (i fileInfo) Sys() any           { return nil }

type dirInfo struct{}

func (dirInfo) Name() string       { return "/" }
func (dirInfo) Size() int64        { return 0 }
func (dirInfo) Mode() os.FileMode  { return os.ModeDir | 0o555 }
func (dirInfo) ModTime() time.Time { return time.Unix(0, 0) }
func (dirInfo) IsDir() bool        { return true }
func (dirInfo) Sys() any           { return nil }

type readFile struct {
	file   *index.File
	reader *vault.Reader
}

func (f *readFile) Close() error               { return nil }
func (f *readFile) Read(p []byte) (int, error) { return f.reader.Read(p) }
func (f *readFile) Seek(offset int64, whence int) (int64, error) {
	return f.reader.Seek(offset, whence)
}
func (f *readFile) Write([]byte) (int, error)          { return 0, os.ErrPermission }
func (f *readFile) Readdir(int) ([]os.FileInfo, error) { return nil, os.ErrInvalid }
func (f *readFile) Stat() (os.FileInfo, error)         { return fileInfo{f.file}, nil }

type dirFile struct {
	fs     *FS
	offset int
}

func (d *dirFile) Close() error                   { return nil }
func (d *dirFile) Read([]byte) (int, error)       { return 0, io.EOF }
func (d *dirFile) Seek(int64, int) (int64, error) { return 0, nil }
func (d *dirFile) Write([]byte) (int, error)      { return 0, os.ErrPermission }
func (d *dirFile) Readdir(count int) ([]os.FileInfo, error) {
	files := d.fs.Service.Index.List()
	out := make([]os.FileInfo, 0, len(files))
	for _, f := range files {
		out = append(out, fileInfo{f})
	}
	return out, nil
}
func (d *dirFile) Stat() (os.FileInfo, error) { return dirInfo{}, nil }
