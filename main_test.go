package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSharedDepartmentUpdates(t *testing.T) {
	a := &app{db: example(), path: filepath.Join(t.TempDir(), "data.json"), origin: "https://mapa.example", sessions: map[string]session{}}
	for _, u := range []Account{{Email: "viewer@renapsi.com", Access: "leitor"}, {Email: "rh@renapsi.com", Access: "admin", Dept: "rh"}} {
		a.db.Accounts[u.Email] = u
		a.sessions[u.Email] = session{u.Email, time.Now().Add(time.Hour)}
	}
	post := func(action, user string, v any) int {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		r := httptest.NewRequest(http.MethodPost, "/api/"+action, bytes.NewReader(b))
		r.AddCookie(&http.Cookie{Name: "rb_session", Value: user})
		r.Header.Set("Origin", a.origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		a.api(w, r)
		return w.Code
	}
	rh := a.db.Departments[0]
	dp := a.db.Departments[1]
	for _, tc := range []struct {
		user string
		data Department
		want int
	}{
		{"viewer@renapsi.com", rh, 403}, {"rh@renapsi.com", dp, 403}, {"rh@renapsi.com", rh, 200}, {"rh@renapsi.com", rh, 409},
	} {
		if n := post("save", tc.user, map[string]any{"Data": tc.data}); n != tc.want {
			t.Fatalf("save %s: %d, expected %d", tc.user, n, tc.want)
		}
	}
	var stored Database
	b, e := os.ReadFile(a.path)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &stored); e != nil {
		t.Fatal(e)
	}
	if stored.Departments[0].Version != 2 || stored.Departments[1].Version != 1 {
		t.Fatal("unexpected persisted versions")
	}
	for _, email := range []string{"user@gmail.com", "user@renapsi.com.br", "user@sub.renapsi.com"} {
		if n := post("activate", "", map[string]any{"Email": email, "Password": "long password", "Accepted": true}); n != 400 {
			t.Fatalf("%s: %d", email, n)
		}
	}
	if n := post("activate", "", map[string]any{"Email": "nova@renapsi.com", "Password": "long password", "Accepted": true, "Code": "invalid"}); n != 403 {
		t.Fatal(n)
	}
}
