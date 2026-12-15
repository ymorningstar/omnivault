package vault

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/ymorningstar/omnivault/internal/chunk"
	vcrypto "github.com/ymorningstar/omnivault/internal/crypto"
	"github.com/ymorningstar/omnivault/internal/index"
	"github.com/ymorningstar/omnivault/internal/storage"
)

const DataShards = 4
const ParityShards = 2
const ChunkSize = 4 * 1024 * 1024

type Service struct {
	Key     []byte
	Index   *index.Index
	Drivers []storage.Driver
}

func saltPath(indexPath string) string { return filepath.Join(filepath.Dir(indexPath), "vault.salt") }

func NewService(indexPath, passphrase string, drivers []storage.Driver) (*Service, error) {
	var salt []byte
	if data, err := os.ReadFile(saltPath(indexPath)); err == nil {
		salt, _ = base64.StdEncoding.DecodeString(string(data))
	} else {
		var err error
		salt, err = vcrypto.NewSalt()
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(indexPath), 0o750); err != nil {
			return nil, err
		}
		if err := os.WriteFile(saltPath(indexPath), []byte(base64.StdEncoding.EncodeToString(salt)), 0o600); err != nil {
			return nil, err
		}
	}
	key, err := vcrypto.DeriveKey(passphrase, salt)
	if err != nil {
		return nil, err
	}
	idx, err := index.Open(indexPath)
	if err != nil {
		return nil, err
	}
	if len(drivers) == 0 {
		return nil, fmt.Errorf("at least one storage driver is required")
	}
	return &Service{Key: key, Index: idx, Drivers: drivers}, nil
}

func (s *Service) driver(name string) storage.Driver {
	for _, d := range s.Drivers {
		if d.Name() == name {
			return d
		}
	}
	return nil
}

func (s *Service) Upload(ctx context.Context, name, mime string, r io.Reader) (*index.File, error) {
	chunks, err := chunk.Split(r, ChunkSize)
	if err != nil {
		return nil, err
	}
	file := &index.File{ID: newID(), Name: name, Mime: mime, Created: time.Now().UTC()}
	for _, c := range chunks {
		existing, ok := s.Index.Chunk(c.Hash)
		if !ok {
			encrypted, err := vcrypto.Encrypt(s.Key, c.Data)
			if err != nil {
				return nil, err
			}
			shards, err := chunk.Encode(encrypted, DataShards, ParityShards)
			if err != nil {
				return nil, err
			}
			locations := make([]index.Shard, len(shards))
			for i, shard := range shards {
				driver := s.Drivers[(c.Index+i)%len(s.Drivers)]
				key := fmt.Sprintf("chunks/%s/shard-%d", c.Hash, i)
				if err := driver.Put(ctx, key, shard); err != nil {
					return nil, fmt.Errorf("store shard on %s: %w", driver.Name(), err)
				}
				locations[i] = index.Shard{Backend: driver.Name(), Key: key}
			}
			if err := s.Index.SetChunk(c.Hash, locations); err != nil {
				return nil, err
			}
			existing = locations
		}
		file.Chunks = append(file.Chunks, index.ChunkRef{Hash: c.Hash, Offset: c.Offset, Length: len(c.Data), EncLength: len(c.Data) + vcrypto.NonceSize + 16, Shards: existing})
		file.Size += int64(len(c.Data))
	}
	if err := s.Index.Put(file); err != nil {
		return nil, err
	}
	return file, nil
}

func (s *Service) chunkPlain(ctx context.Context, ref index.ChunkRef) ([]byte, error) {
	shards := make([][]byte, DataShards+ParityShards)
	for i, loc := range ref.Shards {
		if i >= len(shards) {
			break
		}
		driver := s.driver(loc.Backend)
		if driver == nil {
			continue
		}
		if data, err := driver.Get(ctx, loc.Key); err == nil {
			shards[i] = data
		}
	}
	if shards[0] == nil && shards[1] == nil && shards[2] == nil && shards[3] == nil {
		return nil, fmt.Errorf("no data shards available")
	}
	encrypted, err := chunk.Decode(shards, DataShards, ParityShards)
	if err != nil {
		return nil, err
	}
	return vcrypto.Decrypt(s.Key, encrypted)
}

func (s *Service) ReadAt(ctx context.Context, file *index.File, p []byte, off int64) (int, error) {
	if off >= file.Size {
		return 0, io.EOF
	}
	end := off + int64(len(p))
	if end > file.Size {
		end = file.Size
	}
	read := 0
	for _, ref := range file.Chunks {
		chunkEnd := ref.Offset + int64(ref.Length)
		if chunkEnd <= off || ref.Offset >= end {
			continue
		}
		plain, err := s.chunkPlain(ctx, ref)
		if err != nil {
			return read, err
		}
		start := maxInt64(off, ref.Offset) - ref.Offset
		stop := minInt64(end, chunkEnd) - ref.Offset
		read += copy(p[read:], plain[start:stop])
	}
	if read < len(p) {
		return read, io.EOF
	}
	return read, nil
}

func (s *Service) Repair(ctx context.Context) (int, error) {
	repaired := 0
	for _, file := range s.Index.List() {
		for _, ref := range file.Chunks {
			if _, err := s.chunkPlain(ctx, ref); err != nil {
				return repaired, err
			}
			repaired++
		}
	}
	return repaired, nil
}

func newID() string { b := make([]byte, 12); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
