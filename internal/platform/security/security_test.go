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
		`<a href="/contacts">внутренняя</a> <a href="https://example.test" target="_blank">ссылка</a> ` +
		`<a href="mailto:info@example.test">почта</a> <a href="tel:+79990000000">телефон</a></p>` +
		`<img src="/uploads/photo.jpg" alt="Фото" data-size="50" style="width:999px" onerror="alert(1)">` +
		`<img src="https://example.test/photo.jpg" data-size="37" onload="alert(1)">` +
		`<img src="/uploads/width.jpg" width="600">` +
		`<img src="/uploads/height.jpg" height="400">` +
		`<img src="/uploads/dimensions.jpg" width="600" height="400">` +
		`<img src="/uploads/unsafe-dimensions.jpg" width="-1" height="0" style="width:100vw" onclick="alert(1)">` +
		`<img src="/uploads/non-numeric.jpg" width="100vw" height="calc(100%)">` +
		`<img src="javascript:alert(1)" data-size="100">`
	output := SanitizeHTML(input)
	for _, forbidden := range []string{
		"onclick", "onerror", "onload", "<script", "alert(1)", "style=", "javascript:", `data-size="37"`,
		`width="-1"`, `height="0"`, `width="100vw"`, `height="calc(100%)"`,
	} {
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
	for _, allowed := range []string{
		`href="/contacts"`, `href="https://example.test"`, `href="mailto:info@example.test"`,
		`href="tel:+79990000000"`, `src="/uploads/photo.jpg"`, `src="https://example.test/photo.jpg"`,
		`alt="Фото"`, `data-size="50"`, `src="/uploads/width.jpg" width="600"`,
		`src="/uploads/height.jpg" height="400"`, `src="/uploads/dimensions.jpg" width="600" height="400"`,
	} {
		if !strings.Contains(output, allowed) {
			t.Fatalf("SanitizeHTML() removed allowed %q from %q", allowed, output)
		}
	}
	if strings.Contains(output, `src="javascript:alert(1)"`) {
		t.Fatalf("SanitizeHTML() retained unsafe image URL: %q", output)
	}
}
