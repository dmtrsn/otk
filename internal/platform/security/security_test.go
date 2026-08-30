package security

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestCipherRoundTrip(t *testing.T) {
	t.Parallel()
	key := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{42}, 32))
	cipher, err := NewCipher(key, false)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := cipher.Encrypt("630012345678")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encrypted), "630012345678") {
		t.Fatal("ciphertext contains plaintext")
	}
	decrypted, err := cipher.Decrypt(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != "630012345678" {
		t.Fatalf("Decrypt() = %q", decrypted)
	}
	if !bytes.Equal(cipher.Fingerprint(decrypted), cipher.Fingerprint(decrypted)) {
		t.Fatal("fingerprint is not deterministic")
	}
}

func TestSanitizeHTML(t *testing.T) {
	t.Parallel()
	input := `<h2 onclick="alert(1)">Заголовок</h2><script>alert(1)</script>` +
		`<p style="color:red">Текст <a href="javascript:alert(1)">опасно</a> ` +
		`<a href="https://example.test" target="_blank">ссылка</a></p>`
	output := SanitizeHTML(input)
	for _, forbidden := range []string{"onclick", "<script", "alert(1)", "style=", "javascript:"} {
		if strings.Contains(output, forbidden) {
			t.Fatalf("SanitizeHTML() retained %q in %q", forbidden, output)
		}
	}
	if !strings.Contains(output, `<h2>Заголовок</h2>`) {
		t.Fatalf("SanitizeHTML() removed allowed heading: %q", output)
	}
	if !strings.Contains(output, `rel="noopener noreferrer"`) {
		t.Fatalf("SanitizeHTML() did not protect target=_blank: %q", output)
	}
}
