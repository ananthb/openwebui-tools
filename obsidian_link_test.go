// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestObsidianLink(t *testing.T) {
	webui := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if r.URL.Path != "/api/v1/auths/" || err != nil || cookie.Value != "alice-session" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		io.WriteString(w, `{"id":"alice","email":"alice@example.com","role":"user"}`)
	}))
	defer webui.Close()
	fns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer valid-token" && r.URL.Path == "/api/vault" &&
			r.Header.Get("X-Client") == "openwebui-tools" {
			io.WriteString(w, `{"status":true,"code":1,"data":[]}`)
			return
		}
		io.WriteString(w, `{"status":false,"code":308}`)
	}))
	defer fns.Close()

	const origin = "https://webui.example"
	s := newServer(config{LinkAddr: ":8091", WebUIOrigin: origin, WebUIURL: webui.URL,
		FNSURL: fns.URL, FNSPortal: "https://notes.example", StorePath: filepath.Join(t.TempDir(), "tokens.json")})
	request := func(method, requestOrigin, session, action, token string) *httptest.ResponseRecorder {
		form := url.Values{"action": {action}, "token": {token}, "user": {"bob"}}
		r := httptest.NewRequest(method, origin+obsidianLinkPath, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", requestOrigin)
		if session != "" {
			r.AddCookie(&http.Cookie{Name: "token", Value: session})
		}
		w := httptest.NewRecorder()
		s.obsidianLink(w, r)
		return w
	}
	if w := request("GET", "", "", "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous request got %d", w.Code)
	}
	if w := request("POST", "https://other.example", "alice-session", "connect", "valid-token"); w.Code != http.StatusForbidden {
		t.Fatalf("cross-origin request got %d", w.Code)
	}
	if w := request("POST", origin, "alice-session", "connect", "valid-token"); w.Code != http.StatusSeeOther {
		t.Fatalf("connect got %d: %s", w.Code, w.Body.String())
	}
	if token, _ := s.store.get("alice", "obsidian"); token != "valid-token" {
		t.Fatal("token did not persist for session user")
	}
	if _, exists := s.store.get("bob", "obsidian"); exists {
		t.Fatal("form fields overrode session identity")
	}
	if w := request("POST", origin, "alice-session", "connect", "invalid-token"); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "could not verify") || strings.Contains(w.Body.String(), "invalid-token") {
		t.Fatalf("invalid token got %d: %s", w.Code, w.Body.String())
	}
	result, _, err := s.fnsVaults(ctxWithUser("alice", "", ""), nil, Empty{})
	if err != nil || result.IsError {
		t.Fatalf("failed to use original FNS connection: %v, %v", result, err)
	}
	if err := s.store.set("alice", "obsidian", "expired"); err != nil {
		t.Fatal(err)
	}
	result, _, err = s.fnsVaults(ctxWithUser("alice", "", ""), nil, Empty{})
	if err != nil || !result.IsError || !strings.Contains(resultText(t, result), "reconnect") {
		t.Fatalf("expired credential did not produce MCP tool error: %v, %v", result, err)
	}
	if w := request("POST", origin, "alice-session", "disconnect", ""); w.Code != http.StatusSeeOther {
		t.Fatalf("disconnect got %d", w.Code)
	}
	if _, exists := s.store.get("alice", "obsidian"); exists {
		t.Fatal("token still exists after disconnect")
	}
}
