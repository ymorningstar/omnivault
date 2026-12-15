package crypto

import "testing"

func TestRoundTripAndWrongKey(t *testing.T) {
	salt, _ := NewSalt()
	key, _ := DeriveKey("correct horse battery", salt)
	blob, err := Encrypt(key, []byte("a secret frame"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Decrypt(key, blob)
	if err != nil || string(plain) != "a secret frame" {
		t.Fatalf("roundtrip %v %q", err, plain)
	}
	other, _ := DeriveKey("wrong passphrase", salt)
	if _, err := Decrypt(other, blob); err == nil {
		t.Fatal("wrong key decrypted")
	}
}
