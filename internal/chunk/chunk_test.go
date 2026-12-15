package chunk

import (
	"bytes"
	"testing"
)

func TestParityRecovery(t *testing.T) {
	data := bytes.Repeat([]byte("omnivault-"), 1000)
	shards, err := Encode(data, 4, 2)
	if err != nil {
		t.Fatal(err)
	}
	shards[1] = nil
	shards[3] = nil
	out, err := Decode(shards, 4, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, data) {
		t.Fatal("parity recovery mismatch")
	}
}
func TestParseRange(t *testing.T) {
	s, e, partial, err := ParseRange("bytes=100-199", 1000)
	if err != nil || !partial || s != 100 || e != 199 {
		t.Fatal(s, e, err)
	}
	s, e, _, err = ParseRange("bytes=900-", 1000)
	if err != nil || s != 900 || e != 999 {
		t.Fatal(s, e, err)
	}
	if _, _, _, err := ParseRange("bytes=1000-", 1000); err == nil {
		t.Fatal("expected invalid")
	}
}
func TestSplit(t *testing.T) {
	chunks, err := Split(bytes.NewReader(bytes.Repeat([]byte("x"), 10)), 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 3 {
		t.Fatal(len(chunks))
	}
}
