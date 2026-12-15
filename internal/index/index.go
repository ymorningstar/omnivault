package index

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Shard struct {
	Backend string `json:"backend"`
	Key     string `json:"key"`
}
type ChunkRef struct {
	Hash      string  `json:"hash"`
	Offset    int64   `json:"offset"`
	Length    int     `json:"length"`
	EncLength int     `json:"enc_length"`
	Shards    []Shard `json:"shards"`
}
type File struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Size    int64      `json:"size"`
	Mime    string     `json:"mime"`
	Created time.Time  `json:"created"`
	Chunks  []ChunkRef `json:"chunks"`
}

type Index struct {
	mu     sync.RWMutex
	path   string
	Files  map[string]*File   `json:"files"`
	Chunks map[string][]Shard `json:"chunks"`
}

func Open(path string) (*Index, error) {
	idx := &Index{path: path, Files: map[string]*File{}, Chunks: map[string][]Shard{}}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, idx); err != nil {
			return nil, err
		}
	}
	return idx, nil
}
func (i *Index) saveLocked() error {
	data, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return err
	}
	tmp := i.path + ".tmp"
	if err := os.MkdirAll(filepath.Dir(i.path), 0o750); err != nil {
		return err
	}
	if err := os.WriteFile(tmp, data, 0o640); err != nil {
		return err
	}
	return os.Rename(tmp, i.path)
}
func (i *Index) List() []*File {
	i.mu.RLock()
	defer i.mu.RUnlock()
	out := make([]*File, 0, len(i.Files))
	for _, f := range i.Files {
		copy := *f
		out = append(out, &copy)
	}
	return out
}
func (i *Index) Get(id string) (*File, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	f, ok := i.Files[id]
	if !ok {
		return nil, false
	}
	copy := *f
	return &copy, true
}
func (i *Index) Put(f *File) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Files[f.ID] = f
	return i.saveLocked()
}
func (i *Index) Chunk(hash string) ([]Shard, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	s, ok := i.Chunks[hash]
	return s, ok
}
func (i *Index) SetChunk(hash string, shards []Shard) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.Chunks[hash] = shards
	return i.saveLocked()
}
func (i *Index) Delete(id string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.Files, id)
	return i.saveLocked()
}
func (i *Index) Stats() (int, int) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	chunks := 0
	for _, f := range i.Files {
		chunks += len(f.Chunks)
	}
	return len(i.Files), chunks
}
