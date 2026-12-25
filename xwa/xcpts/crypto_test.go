package xcpts

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/askasoft/pango/ran"
)

func TestSHA256Hash(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{
			input: "",
			want:  fmt.Sprintf("%x", sha256.Sum256([]byte(""))),
		},
		{
			input: "hello",
			want:  fmt.Sprintf("%x", sha256.Sum256([]byte("hello"))),
		},
		{
			input: "GoLang",
			want:  fmt.Sprintf("%x", sha256.Sum256([]byte("GoLang"))),
		},
		{
			input: "The quick brown fox jumps over the lazy dog",
			want:  fmt.Sprintf("%x", sha256.Sum256([]byte("The quick brown fox jumps over the lazy dog"))),
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := SHA256Hash(tt.input)
			if got != tt.want {
				t.Errorf("Hash(%q) = %s, want %s", tt.input, got, tt.want)
			}
		})
	}
}

func TestEncryptDecryptString(t *testing.T) {
	secret, hkdfinfo := "secret", "info"

	raws := []string{"enc:"}
	for i := range 1000 {
		raws = append(raws, ran.RandString(i))
	}

	for _, raw := range raws {
		enc := MustEncryptString(secret, hkdfinfo, raw)

		if raw != "" && !IsEncryptedString(enc) {
			t.Fatalf("%s -> %s : not a encrypted string", raw, enc)
		}

		dec := MustDecryptString(secret, hkdfinfo, enc)
		if raw != dec {
			t.Fatalf("%s: E(%s) != D(%s)", raw, enc, dec)
		}
	}
}
