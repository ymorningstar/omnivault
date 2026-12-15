package vault

import (
	"context"
	"io"

	"github.com/ymorningstar/omnivault/internal/index"
)

type Reader struct {
	ctx     context.Context
	service *Service
	file    *index.File
	offset  int64
}

func NewReader(ctx context.Context, s *Service, f *index.File) *Reader {
	return &Reader{ctx: ctx, service: s, file: f}
}
func (r *Reader) Read(p []byte) (int, error) {
	n, err := r.service.ReadAt(r.ctx, r.file, p, r.offset)
	r.offset += int64(n)
	return n, err
}
func (r *Reader) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekStart:
		r.offset = offset
	case io.SeekCurrent:
		r.offset += offset
	case io.SeekEnd:
		r.offset = r.file.Size + offset
	}
	if r.offset < 0 {
		return 0, io.ErrUnexpectedEOF
	}
	return r.offset, nil
}
