package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/studio-b12/gowebdav"
)

type Driver interface {
	Name() string
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
	Health(ctx context.Context) error
}

type Local struct{ Root string }

func (d Local) Name() string { return "local" }
func (d Local) path(key string) (string, error) {
	clean := filepath.Clean(strings.TrimPrefix(key, "/"))
	if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", fmt.Errorf("invalid key")
	}
	return filepath.Join(d.Root, clean), nil
}
func (d Local) Put(_ context.Context, key string, data []byte) error {
	path, err := d.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o640)
}
func (d Local) Get(_ context.Context, key string) ([]byte, error) {
	path, err := d.path(key)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}
func (d Local) Delete(_ context.Context, key string) error {
	path, err := d.path(key)
	if err != nil {
		return err
	}
	return os.Remove(path)
}
func (d Local) Health(context.Context) error { return os.MkdirAll(d.Root, 0o750) }

type WebDAV struct {
	Name_  string
	Client *gowebdav.Client
}

func (d WebDAV) Name() string { return d.Name_ }
func (d WebDAV) Put(_ context.Context, key string, data []byte) error {
	return d.Client.Write(key, data, 0o640)
}
func (d WebDAV) Get(_ context.Context, key string) ([]byte, error) { return d.Client.Read(key) }
func (d WebDAV) Delete(_ context.Context, key string) error        { return d.Client.Remove(key) }
func (d WebDAV) Health(context.Context) error                      { _, err := d.Client.ReadDir("/"); return err }

type S3 struct {
	Name_  string
	Client *minio.Client
	Bucket string
}

func (d S3) Name() string { return d.Name_ }
func (d S3) Put(ctx context.Context, key string, data []byte) error {
	_, err := d.Client.PutObject(ctx, d.Bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{})
	return err
}
func (d S3) Get(ctx context.Context, key string) ([]byte, error) {
	obj, err := d.Client.GetObject(ctx, d.Bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()
	return io.ReadAll(obj)
}
func (d S3) Delete(ctx context.Context, key string) error {
	return d.Client.RemoveObject(ctx, d.Bucket, key, minio.RemoveObjectOptions{})
}
func (d S3) Health(ctx context.Context) error {
	_, err := d.Client.BucketExists(ctx, d.Bucket)
	return err
}

func NewS3(name, endpoint, access, secret, bucket string) (S3, error) {
	client, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(access, secret, ""), Secure: true})
	return S3{Name_: name, Client: client, Bucket: bucket}, err
}

type Telegram struct {
	Name_  string
	Token  string
	ChatID string
	HTTP   Client
}
type Client interface {
	Do(req *HTTPRequest) (*HTTPResponse, error)
}
type HTTPRequest struct {
	Method, URL string
	Body        io.Reader
	ContentType string
}
type HTTPResponse struct {
	Status int
	Body   io.ReadCloser
}

func (d Telegram) Name() string                 { return d.Name_ }
func (d Telegram) Health(context.Context) error { return nil }
func (d Telegram) Put(ctx context.Context, key string, data []byte) error {
	return fmt.Errorf("telegram transport requires gotd/td MTProto; Bot API adapter not configured")
}
func (d Telegram) Get(context.Context, string) ([]byte, error) {
	return nil, fmt.Errorf("telegram transport not configured")
}
func (d Telegram) Delete(context.Context, string) error { return nil }
