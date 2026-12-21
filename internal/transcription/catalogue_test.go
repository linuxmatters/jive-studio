package transcription

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestFailedVerificationKeepsModelChoice(t *testing.T) {
	body := []byte("corrupt")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(body)
	}))
	defer server.Close()
	dir := t.TempDir()
	before := Selected(dir)
	m := DesktopModels[1]
	m.Source, m.Bytes = server.URL, int64(len(body))
	var received bytes.Buffer
	if err := m.Select(t.Context(), dir, &received); err == nil || !bytes.Equal(received.Bytes(), body) {
		t.Fatalf("expected verification to reject the received weights: %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 || Selected(dir).ID != before.ID {
		t.Fatalf("failed download left weights or changed selection: %v, %v", files, err)
	}
}
