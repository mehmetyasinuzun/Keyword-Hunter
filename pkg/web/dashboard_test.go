package web

import (
	"net/http"
	"strings"
	"testing"

	"keywordhunter-mvp/pkg/storage"
)

func TestCaseHandoff(t *testing.T) {
	s := newTestServer(t)
	session, _ := login(t, s)
	var ids []int64
	if n, err := s.db.SaveResultsWithIDs([]storage.SearchResult{
		{Title: "private-title", URL: "https://example.invalid/a", Source: "fixture", Query: "private-query", Criticality: 3},
		{Title: "other", URL: "https://example.invalid/b", Source: "fixture", Query: "other", Criticality: 1},
	}, &ids); err != nil || n != 2 {
		t.Fatalf("seed: %d %v", n, err)
	}
	if _, err := s.db.UpdateResultCase(ids[0], "investigating", "private-note"); err != nil {
		t.Fatal(err)
	}
	for lang, labels := range map[string][]string{"tr": {"Durum atanmamış: 1", "İnceleniyor: 1", "Yeni: 0"}, "en": {"No status: 1", "Investigating: 1", "New: 0"}} {
		cookies := []*http.Cookie{session, {Name: "lang", Value: lang}}
		w := do(s, http.MethodGet, "/dashboard", nil, cookies, nil)
		_, rest, ok := strings.Cut(w.Body.String(), `data-copy="KeywordHunter · `)
		if !ok || w.Code != 200 {
			t.Fatalf("%s: handoff missing", lang)
		}
		brief, _, _ := strings.Cut(rest, `"`)
		for _, label := range labels {
			if !strings.Contains(brief, label) {
				t.Errorf("missing %q in %s", label, brief)
			}
		}
		if strings.Contains(brief, "private-") || strings.Contains(brief, "example.invalid") {
			t.Error("unexpected record details")
		}
		w = do(s, http.MethodGet, "/results?case=none", nil, cookies, nil)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `value="none" selected`) || strings.Contains(w.Body.String(), "private-title") || !strings.Contains(w.Body.String(), "example.invalid/b") {
			t.Errorf("%s: no-status filter mismatch", lang)
		}
	}
}
