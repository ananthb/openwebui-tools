// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
	"time"
)

const obsidianLinkPath = "/connections/obsidian"

var obsidianLinkPage = template.Must(template.New("obsidian").Parse(`<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Connect Obsidian</title>
<style>
body { font: 1rem/1.55 system-ui, sans-serif; color-scheme: light dark; max-width: 36rem; margin: 8vh auto; padding: 0 1.25rem; }
input { display: block; box-sizing: border-box; width: 100%; padding: .6rem; margin: .4rem 0 1rem; }
button { padding: .5rem 1rem; cursor: pointer; }
form + form { margin-top: 1rem; }
</style>
<main>
<h1>Connect Obsidian</h1>
<p>Signed in to Open WebUI as {{.Email}}.</p>
<p>{{if .Connected}}A Fast Note Sync token is saved for this account.{{else}}No Fast Note Sync token is saved for this account.{{end}}</p>
{{if .Message}}<p role="status">{{.Message}}</p>{{end}}
<p>Sign in to <a href="{{.Portal}}" target="_blank" rel="noopener noreferrer">Fast Note Sync</a> and create an API token with scope <code>p:rest c:openwebui-tools f:note_rw</code>. This gives Open WebUI tools access to read and edit your notes.</p>
<form method="post" action="/connections/obsidian">
<label for="token">Fast Note Sync API token</label>
<input id="token" name="token" type="password" autocomplete="off" required maxlength="8192">
<button name="action" value="connect">Save token</button>
</form>
{{if .Connected}}<form method="post" action="/connections/obsidian">
<button name="action" value="disconnect">Disconnect Obsidian</button>
</form>{{end}}
<p><a href="/">Return to Open WebUI</a></p>
</main>
</html>`))

var sessionClient = &http.Client{
	Timeout:       5 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (s *server) obsidianLink(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodPost && r.Header.Get("Origin") != s.cfg.WebUIOrigin {
		http.Error(w, "Invalid request origin", http.StatusForbidden)
		return
	}
	cookie, err := r.Cookie("token")
	if err != nil || cookie.Value == "" {
		http.Error(w, "Sign in to Open WebUI first, then open this page again.", http.StatusUnauthorized)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, strings.TrimRight(s.cfg.WebUIURL, "/")+"/api/v1/auths/", nil)
	if err != nil {
		http.Error(w, "Open WebUI session verification is unavailable.", http.StatusBadGateway)
		return
	}
	req.AddCookie(cookie)
	resp, err := sessionClient.Do(req)
	if err != nil {
		http.Error(w, "Open WebUI session verification is unavailable.", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	var user struct {
		ID, Email, Role string
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&user) != nil ||
		user.ID == "" || (user.Role != "user" && user.Role != "admin") {
		http.Error(w, "Sign in to an approved Open WebUI account first.", http.StatusUnauthorized)
		return
	}

	page := struct {
		Email, Portal, Message string
		Connected              bool
	}{Email: user.Email, Portal: s.cfg.FNSPortal}
	if r.Method == http.MethodPost {
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form", http.StatusBadRequest)
			return
		}
		var token string
		switch r.PostForm.Get("action") {
		case "connect":
			token = strings.TrimSpace(r.PostForm.Get("token"))
			if token == "" || len(token) > 8192 {
				http.Error(w, "Invalid token", http.StatusBadRequest)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			body, err := s.fns.doToken(ctx, token, http.MethodGet, "/api/vault", nil)
			var result fnsEnvelope
			if err != nil || json.Unmarshal(body, &result) != nil || result.Status == nil || !*result.Status {
				page.Message = "Fast Note Sync could not verify the token. Check its scope and expiration, then try again."
			}
		case "disconnect":
		default:
			http.Error(w, "Invalid action", http.StatusBadRequest)
			return
		}
		if page.Message == "" {
			if err := s.store.set(user.ID, "obsidian", token); err != nil {
				page.Message = "Could not save the change. Try again."
			} else {
				http.Redirect(w, r, obsidianLinkPath, http.StatusSeeOther)
				return
			}
		}
	}
	_, page.Connected = s.store.get(user.ID, "obsidian")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = obsidianLinkPage.Execute(w, page)
}
