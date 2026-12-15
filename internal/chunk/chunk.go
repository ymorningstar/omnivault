package chunk

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	"github.com/klauspost/reedsolomon"
)

const DefaultChunkSize = 4 * 1024 * 1024

// Chunk is one plaintext window of a file plus its content address.
type Chunk struct {
	Index  int
	Offset int64
	Hash   string
	Data   []byte
}

func Split(r io.Reader, size int) ([]Chunk, error) {
	if size <= 0 {
		size = DefaultChunkSize
	}
	var chunks []Chunk
	buffer := make([]byte, size)
	offset := int64(0)
	for index := 0; ; index++ {
		n, err := io.ReadFull(r, buffer)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return nil, err
		}
		if n > 0 {
			data := make([]byte, n)
			copy(data, buffer[:n])
			sum := sha256.Sum256(data)
			chunks = append(chunks, Chunk{Index: index, Offset: offset, Hash: hex.EncodeToString(sum[:]), Data: data})
			offset += int64(n)
		}
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
	}
	return chunks, nil
}

// Encode produces dataShards data shards and parityShards parity shards.
func Encode(data []byte, dataShards, parityShards int) ([][]byte, error) {
	if dataShards < 2 || parityShards < 1 {
		return nil, fmt.Errorf("invalid shard counts")
	}
	enc, err := reedsolomon.New(dataShards, parityShards)
	if err != nil {
		return nil, err
	}
	shards, err := enc.Split(data)
	if err != nil {
		return nil, err
	}
	if err := enc.Encode(shards); err != nil {
		return nil, err
	}
	return shards, nil
}

// Decode reconstructs data from any dataShards of the shard set. Missing shards are nil.
func Decode(shards [][]byte, dataShards, parityShards int) ([]byte, error) {
	enc, err := reedsolomon.New(dataShards, parityShards)
	if err != nil {
		return nil, err
	}
	if err := enc.Reconstruct(shards); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := enc.Join(&out, shards, len(shards[0])*dataShards); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func RangeWindow(start, end, chunkSize int64) (first, last int) {
	if chunkSize <= 0 {
		chunkSize = DefaultChunkSize
	}
	return int(start / chunkSize), int((end - 1) / chunkSize)
}

func ParseRange(header string, size int64) (start, end int64, ok bool, err error) {
	if header == "" {
		return 0, size - 1, false, nil
	}
	var s, e int64
	if _, err = fmt.Sscanf(header, "bytes=%d-%d", &s, &e); err == nil {
		if s < 0 || s >= size {
			return 0, 0, false, fmt.Errorf("invalid range")
		}
		if e >= size {
			e = size - 1
		}
		if e < s {
			return 0, 0, false, fmt.Errorf("invalid range")
		}
		return s, e, true, nil
	}
	if _, err = fmt.Sscanf(header, "bytes=%d-", &s); err == nil {
		if s < 0 || s >= size {
			return 0, 0, false, fmt.Errorf("invalid range")
		}
		return s, size - 1, true, nil
	}
	return 0, 0, false, fmt.Errorf("unsupported range %q", header)
}
