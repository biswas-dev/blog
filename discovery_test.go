package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLLMsTxt(t *testing.T) {
	w := httptest.NewRecorder()
	llmsTxtHandler(w, httptest.NewRequest("GET", "/llms.txt", nil))
	if got := w.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if !strings.HasPrefix(w.Body.String(), "# Engineering Insights\n") {
		t.Errorf("unexpected body: %q", w.Body.String())
	}
}
