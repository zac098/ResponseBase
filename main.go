package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed index.html app.js style.css terms/TERMS_OF_USE.txt
var assets embed.FS

type session struct {
	Email string
	Until time.Time
}
type app struct {
	sync.Mutex
	db                      Database
	path, origin, bootstrap string
	sessions                map[string]session
	failures                map[string]int
	reset                   time.Time
}

func token() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func password(s, salt string) string {
	v, e := pbkdf2.Key(sha256.New, s, []byte(salt), 600000, 32)
	if e != nil {
		panic(e)
	}
	return hex.EncodeToString(v)
}
func (a *app) save() error {
	b, e := json.Marshal(a.db)
	if e != nil {
		return e
	}
	tmp, e := os.CreateTemp(filepath.Dir(a.path), ".state-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	if _, e = tmp.Write(b); e == nil {
		e = tmp.Sync()
	}
	ce := tmp.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(tmp.Name(), a.path)
}
func (a *app) api(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	fail := func(n int, msg string) { w.WriteHeader(n); json.NewEncoder(w).Encode(map[string]string{"error": msg}) }
	reply := func(v any) { json.NewEncoder(w).Encode(v) }
	a.Lock()
	defer a.Unlock()
	path := strings.TrimPrefix(r.URL.Path, "/api/")
	if r.Method == "POST" {
		if r.Header.Get("Origin") != a.origin || r.Header.Get("Content-Type") != "application/json" {
			fail(403, "Origem inválida.")
			return
		}
	} else if r.Method != "GET" || path != "state" {
		fail(405, "Método inválido.")
		return
	}
	var in struct {
		Email, Password, Code, Access, Dept, Name string
		Accepted                                  bool
		Data                                      Department
	}
	if r.Method == "POST" {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&in); err != nil {
			fail(400, "Pedido inválido.")
			return
		}
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	var sid string
	if c, e := r.Cookie("rb_session"); e == nil {
		sid = c.Value
	}
	s := a.sessions[sid]
	u, logged := a.db.Accounts[s.Email]
	logged = logged && s.Until.After(time.Now())
	begin := func(email string) {
		now := time.Now()
		for k, v := range a.sessions {
			if !v.Until.After(now) {
				delete(a.sessions, k)
			}
		}
		id := token()
		a.sessions[id] = session{email, now.Add(8 * time.Hour)}
		http.SetCookie(w, &http.Cookie{Name: "rb_session", Value: id, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(a.origin, "https:"), SameSite: http.SameSiteStrictMode, MaxAge: 28800})
	}
	if path == "login" || path == "activate" {
		if time.Now().After(a.reset) {
			a.failures = map[string]int{}
			a.reset = time.Now().Add(10 * time.Minute)
		}
		if a.failures[in.Email] >= 12 {
			fail(429, "Aguarde dez minutos para tentar novamente.")
			return
		}
		if !emailPattern.MatchString(in.Email) || len(in.Password) > 512 {
			fail(400, "Use seu e-mail @renapsi.com e uma senha válida.")
			return
		}
		if path == "login" {
			user, ok := a.db.Accounts[in.Email]
			if !ok || subtle.ConstantTimeCompare([]byte(password(in.Password, user.Salt)), []byte(user.Hash)) != 1 {
				a.failures[in.Email]++
				fail(401, "E-mail ou senha incorretos.")
				return
			}
			begin(in.Email)
			reply(true)
			return
		}
		if len(in.Password) < 10 || !in.Accepted {
			fail(400, "Aceite os termos e use pelo menos 10 caracteres na senha.")
			return
		}
		inv, ok := a.db.Invites[digest(in.Code)]
		first := len(a.db.Accounts) == 0 && a.bootstrap != "" && subtle.ConstantTimeCompare([]byte(in.Code), []byte(a.bootstrap)) == 1
		if first {
			inv = Invite{Email: in.Email, Access: "geral"}
		} else if !ok || !inv.Expires.After(time.Now()) || inv.Email != in.Email {
			fail(403, "Convite inválido ou expirado.")
			return
		}
		if _, exists := a.db.Accounts[in.Email]; exists {
			fail(409, "Conta já cadastrada.")
			return
		}
		salt := token()
		a.db.Accounts[in.Email] = Account{in.Email, inv.Access, inv.Dept, salt, password(in.Password, salt)}
		delete(a.db.Invites, digest(in.Code))
		if e := a.save(); e != nil {
			delete(a.db.Accounts, in.Email)
			if ok {
				a.db.Invites[digest(in.Code)] = inv
			}
			fail(500, "Falha ao salvar.")
			return
		}
		a.bootstrap = ""
		begin(in.Email)
		reply(true)
		return
	}
	if !logged {
		fail(401, "Entre com sua conta.")
		return
	}
	switch path {
	case "state":
		reply(map[string]any{"email": u.Email, "access": u.Access, "dept": u.Dept, "departments": a.db.Departments})
	case "logout":
		delete(a.sessions, sid)
		reply(true)
	case "invite":
		if u.Access != "geral" {
			fail(403, "Acesso restrito.")
			return
		}
		found := false
		for _, d := range a.db.Departments {
			if d.ID == in.Dept {
				found = true
			}
		}
		if !emailPattern.MatchString(in.Email) || (in.Access != "leitor" && in.Access != "admin") || !found {
			fail(400, "Confira o e-mail, perfil e setor.")
			return
		}
		if _, exists := a.db.Accounts[in.Email]; exists {
			fail(409, "Conta já cadastrada.")
			return
		}
		code := token()
		key := digest(code)
		a.db.Invites[key] = Invite{in.Email, in.Access, in.Dept, time.Now().Add(24 * time.Hour)}
		if e := a.save(); e != nil {
			delete(a.db.Invites, key)
			fail(500, "Falha ao salvar.")
			return
		}
		reply(map[string]string{"code": code})
	case "department":
		if u.Access != "geral" {
			fail(403, "Acesso restrito.")
			return
		}
		name := strings.TrimSpace(in.Name)
		if name == "" || len(name) > 160 {
			fail(400, "Nome inválido.")
			return
		}
		d := newDept(token()[:16], name)
		a.db.Departments = append(a.db.Departments, d)
		if e := a.save(); e != nil {
			a.db.Departments = a.db.Departments[:len(a.db.Departments)-1]
			fail(500, "Falha ao salvar.")
			return
		}
		reply(d.ID)
	case "save":
		for i, old := range a.db.Departments {
			if old.ID != in.Data.ID {
				continue
			}
			if u.Access != "geral" && (u.Access != "admin" || u.Dept != old.ID) {
				fail(403, "Sem permissão para editar este setor.")
				return
			}
			if old.Version != in.Data.Version {
				fail(409, "O setor foi atualizado por outra pessoa. Reabra a edição.")
				return
			}
			if e := checkDept(in.Data); e != nil {
				fail(400, e.Error())
				return
			}
			in.Data.Name = old.Name
			in.Data.Version++
			a.db.Departments[i] = in.Data
			if e := a.save(); e != nil {
				a.db.Departments[i] = old
				fail(500, "Falha ao salvar.")
				return
			}
			reply(true)
			return
		}
		fail(404, "Setor desconhecido.")
	default:
		fail(404, "Operação desconhecida.")
	}
}
func httpsOrigin(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == ""
}
func browser(s string) {
	if os.Getenv("RB_NO_BROWSER") != "" {
		return
	}
	if runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", s).Start()
	} else {
		exec.Command("xdg-open", s).Start()
	}
}
func run() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	base := filepath.Dir(exe)
	if b, e := os.ReadFile(filepath.Join(base, "servidor.txt")); e == nil && strings.TrimSpace(string(b)) != "" {
		s := strings.TrimSpace(string(b))
		if !httpsOrigin(s) {
			return errors.New("use uma origem HTTPS válida em servidor.txt")
		}
		browser(s)
		return nil
	}
	path := os.Getenv("RB_DATA")
	if path == "" {
		path = filepath.Join(base, "dados")
	}
	if e = os.MkdirAll(path, 0700); e != nil {
		return e
	}
	a := &app{path: filepath.Join(path, "base.json"), sessions: map[string]session{}, db: example()}
	if b, e := os.ReadFile(a.path); e == nil {
		if e = json.Unmarshal(b, &a.db); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	port := os.Getenv("RB_PORT")
	if port == "" {
		port = "18765"
	}
	addr := "127.0.0.1:" + port
	ln, e := net.Listen("tcp", addr)
	if e != nil {
		return fmt.Errorf("porta %s ocupada; use a janela já aberta ou configure RB_PORT: %w", port, e)
	}
	defer ln.Close()
	a.origin = "http://" + ln.Addr().String()
	if s := os.Getenv("RB_ORIGIN"); s != "" {
		if !httpsOrigin(s) {
			return errors.New("RB_ORIGIN deve ser uma origem HTTPS")
		}
		a.origin = s
	}
	target := a.origin
	if len(a.db.Accounts) == 0 {
		a.bootstrap = token()
		target += "/#ativar=" + a.bootstrap
	}
	fmt.Println("Abra o ResponseBase em", target)
	browser(target)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/", a.api)
	mux.Handle("/", http.FileServer(http.FS(assets)))
	host, _ := url.Parse(a.origin)
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host.Host {
			http.Error(w, "Host inválido", 403)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		mux.ServeHTTP(w, r)
	})}
	return srv.Serve(ln)
}
func main() {
	if e := run(); e != nil {
		log.Println(e)
		if runtime.GOOS == "windows" {
			fmt.Println("Pressione Enter para sair.")
			fmt.Scanln()
		}
		os.Exit(1)
	}
}
