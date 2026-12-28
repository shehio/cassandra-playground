package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shehio/anti-entropy/src/anti_entropy/node"
)

func TestSyncKeepsLaterLocalWrite(t *testing.T) {
	n = node.NewNode(1)
	peerState := `{"state":{"k":"x"},"version":{"k":3}}`

	sync := func() {
		w := httptest.NewRecorder()
		handleSync(w, httptest.NewRequest(http.MethodPost, "/sync", strings.NewReader(peerState)))
		if w.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", w.Code)
		}
	}

	sync()
	if got := n.GetVersion()["k"]; got != 3 {
		t.Errorf("Expected the peer's version 3, got %d", got)
	}

	n.UpdateState("k", "new")
	sync()
	if got := n.GetState()["k"]; got != "new" {
		t.Errorf("Expected the local write to survive the sync, got %s", got)
	}
}
