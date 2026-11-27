package ssh

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"charm.land/wish/v2/testsession"
	gossh "golang.org/x/crypto/ssh"
)

func TestAPIURL(t *testing.T) {
	for in, want := range map[string]string{
		":8080":          "http://localhost:8080",
		"0.0.0.0:8080":   "http://localhost:8080",
		"[::]:9000":      "http://localhost:9000",
		"127.0.0.1:8080": "http://127.0.0.1:8080",
		"api.local:80":   "http://api.local:80",
		"weird":          "http://weird",
	} {
		if got := APIURL(in); got != want {
			t.Errorf("APIURL(%q) = %q, want %q", in, got, want)
		}
	}
}

type apiCall struct{ method, path, auth string }

// fakeAPI answers login (token "tok-<name>", admin for boss@) and records every call.
type fakeAPI struct {
	mu    sync.Mutex
	calls []apiCall
}

func (f *fakeAPI) seen(method, path, auth string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c.method == method && c.path == path && c.auth == auth {
			return true
		}
	}
	return false
}

func (f *fakeAPI) anyWith(auth string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c.auth == auth {
			return true
		}
	}
	return false
}

func newFakeAPI(t *testing.T) (*fakeAPI, string) {
	t.Helper()
	f := &fakeAPI{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.calls = append(f.calls, apiCall{r.Method, r.URL.Path, r.Header.Get("Authorization")})
		f.mu.Unlock()
		switch r.URL.Path {
		case "/auth/login":
			var body map[string]string
			json.NewDecoder(r.Body).Decode(&body)
			name := strings.SplitN(body["email"], "@", 2)[0]
			role := "client"
			if name == "boss" {
				role = "admin"
			}
			json.NewEncoder(w).Encode(map[string]string{"token": "tok-" + name, "role": role})
		case "/orders":
			w.Write([]byte(`{"orders":[]}`))
		case "/admin/orders":
			w.Write([]byte(`{"orders":[]}`))
		default:
			w.Write([]byte(`{"message":"ok"}`))
		}
	}))
	t.Cleanup(server.Close)
	return f, server.URL
}

// terminal is an SSH session with a pseudo terminal, with what the server printed collected so far.
type terminal struct {
	t     *testing.T
	conn  *gossh.Client
	sess  *gossh.Session
	stdin interface{ Write([]byte) (int, error) }
	mu    sync.Mutex
	out   bytes.Buffer
}

func (tm *terminal) Write(p []byte) (int, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.out.Write(p)
}

func (tm *terminal) output() string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.out.String()
}

// connect opens a session with a pseudo terminal on a server and starts its shell.
func connect(t *testing.T, addr string) *terminal {
	t.Helper()
	conn, err := gossh.Dial("tcp", addr, &gossh.ClientConfig{User: "tester", HostKeyCallback: gossh.InsecureIgnoreHostKey()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	sess, err := conn.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	tm := &terminal{t: t, conn: conn, sess: sess}
	if err := sess.RequestPty("xterm-256color", 30, 100, gossh.TerminalModes{}); err != nil {
		t.Fatal(err)
	}
	sess.Stdout, sess.Stderr = tm, tm
	if tm.stdin, err = sess.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatal(err)
	}
	return tm
}

// waitFor waits until the terminal output contains text.
func (tm *terminal) waitFor(text string) {
	tm.t.Helper()
	until(tm.t, "the terminal to show "+text, func() bool { return strings.Contains(tm.output(), text) })
}

func (tm *terminal) send(keys string) {
	tm.t.Helper()
	if _, err := tm.stdin.Write([]byte(keys)); err != nil {
		tm.t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond) // the forms need a moment between two answers
}

func until(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// startServers runs the client and admin servers on free ports and returns their addresses.
func startServers(t *testing.T, apiURL string) (clientAddr, adminAddr string) {
	t.Helper()
	key := filepath.Join(t.TempDir(), "keys", "host_ed25519")
	cs, err := NewClientServer("127.0.0.1:0", key, apiURL)
	if err != nil {
		t.Fatal(err)
	}
	as, err := NewAdminServer("127.0.0.1:0", key, apiURL)
	if err != nil {
		t.Fatal(err)
	}
	return testsession.Listen(t, cs), testsession.Listen(t, as)
}

// logIn goes from the first screen of the client app to the menu, as the given user.
func logIn(tm *terminal, email, password string) {
	tm.waitFor("Create an account")
	tm.send("\r") // Log in
	tm.waitFor("Email")
	tm.send(email + "\r")
	tm.send(password + "\r")
}

func TestTheClientAppIsServedOverSSH(t *testing.T) {
	_, url := newFakeAPI(t)
	clientAddr, _ := startServers(t, url)
	tm := connect(t, clientAddr)
	tm.waitFor("Welcome. What would you like to do?")
	for _, want := range []string{"Log in", "Create an account", "Confirm my account", "Forgot my password", "Quit"} {
		if !strings.Contains(tm.output(), want) {
			t.Errorf("the welcome menu must show %q:\n%q", want, tm.output())
		}
	}
}

func TestTheAdminAppIsServedOverSSH(t *testing.T) {
	_, url := newFakeAPI(t)
	_, adminAddr := startServers(t, url)
	tm := connect(t, adminAddr)
	tm.waitFor("Administration")
	tm.waitFor("Password")
}

func TestALoginOverSSHReachesTheAPIWithItsOwnToken(t *testing.T) {
	api, url := newFakeAPI(t)
	clientAddr, _ := startServers(t, url)
	tm := connect(t, clientAddr)
	logIn(tm, "alice@shop.local", "secret-pass-1")

	until(t, "the login call", func() bool { return api.seen("POST", "/auth/login", "") })
	tm.waitFor("You are logged in as client")
	tm.send("\x1b[B\x1b[B\r") // down, down, enter: Orders
	until(t, "the orders call with alice's token", func() bool { return api.seen("GET", "/orders", "Bearer tok-alice") })
}

func TestTheAdminAppWorksOverSSHForAnAdministrator(t *testing.T) {
	api, url := newFakeAPI(t)
	_, adminAddr := startServers(t, url)
	tm := connect(t, adminAddr)
	tm.waitFor("Administration")
	tm.send("boss@shop.local\r")
	tm.send("secret-pass-1\r")
	tm.waitFor("What would you like to manage?")
	tm.send("\r") // Orders
	until(t, "the admin orders call", func() bool { return api.seen("GET", "/admin/orders", "Bearer tok-boss") })
}

func TestTheAdminAppRefusesACustomerOverSSH(t *testing.T) {
	api, url := newFakeAPI(t)
	_, adminAddr := startServers(t, url)
	tm := connect(t, adminAddr)
	tm.waitFor("Administration")
	tm.send("alice@shop.local\r")
	tm.send("secret-pass-1\r")
	tm.waitFor("this account is not an administrator")
	until(t, "the customer's session to be closed", func() bool { return api.seen("POST", "/auth/logout", "Bearer tok-alice") })
}

func TestTwoSessionsNeverShareALogin(t *testing.T) {
	api, url := newFakeAPI(t)
	clientAddr, _ := startServers(t, url)
	alice, bob := connect(t, clientAddr), connect(t, clientAddr)
	logIn(alice, "alice@shop.local", "secret-pass-1")
	logIn(bob, "bob@shop.local", "secret-pass-2")
	alice.waitFor("You are logged in as client")
	bob.waitFor("You are logged in as client")

	alice.send("\x1b[B\x1b[B\r")
	bob.send("\x1b[B\x1b[B\r")
	until(t, "both orders calls", func() bool {
		return api.seen("GET", "/orders", "Bearer tok-alice") && api.seen("GET", "/orders", "Bearer tok-bob")
	})
}

func TestClosingTheTerminalLogsTheUserOut(t *testing.T) {
	api, url := newFakeAPI(t)
	clientAddr, _ := startServers(t, url)
	tm := connect(t, clientAddr)
	logIn(tm, "alice@shop.local", "secret-pass-1")
	tm.waitFor("You are logged in as client")

	tm.conn.Close() // the connection ends without a logout, like a closed terminal window
	until(t, "the token to be revoked", func() bool { return api.seen("POST", "/auth/logout", "Bearer tok-alice") })
}

func TestQuittingTheAppLogsTheUserOutEvenIfTheConnectionStaysOpen(t *testing.T) {
	api, url := newFakeAPI(t)
	clientAddr, _ := startServers(t, url)
	tm := connect(t, clientAddr)
	logIn(tm, "alice@shop.local", "secret-pass-1")
	tm.waitFor("You are logged in as client")

	tm.send("q") // quit from the menu; the SSH connection is still open
	until(t, "the token to be revoked", func() bool { return api.seen("POST", "/auth/logout", "Bearer tok-alice") })
}

func TestLoggingOutThenClosingDoesNotLogOutTwice(t *testing.T) {
	api, url := newFakeAPI(t)
	clientAddr, _ := startServers(t, url)
	tm := connect(t, clientAddr)
	logIn(tm, "alice@shop.local", "secret-pass-1")
	tm.waitFor("You are logged in as client")
	tm.send("\x1b[B\x1b[B\x1b[B\r") // Log out
	until(t, "the logout call", func() bool { return api.seen("POST", "/auth/logout", "Bearer tok-alice") })

	tm.conn.Close()
	time.Sleep(300 * time.Millisecond)
	api.mu.Lock()
	defer api.mu.Unlock()
	logouts := 0
	for _, c := range api.calls {
		if c.path == "/auth/logout" {
			logouts++
		}
	}
	if logouts != 1 {
		t.Errorf("one logout expected, got %d", logouts)
	}
}

func TestASessionWithoutATerminalIsRefused(t *testing.T) {
	_, url := newFakeAPI(t)
	clientAddr, _ := startServers(t, url)
	sess, err := testsession.NewClientSession(t, clientAddr, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	sess.Stdout = &out
	if err := sess.Run("echo hello"); err == nil {
		t.Error("a command without a terminal must fail")
	}
	if !strings.Contains(out.String(), "Requires an active PTY") {
		t.Errorf("output: %q", out.String())
	}
}

func TestStartReportsABusyPort(t *testing.T) {
	_, url := newFakeAPI(t)
	key := filepath.Join(t.TempDir(), "k")
	stop, err := Start(Options{ClientAddr: "127.0.0.1:0", AdminAddr: "127.0.0.1:0", HostKeyPath: key, APIURL: url})
	if err != nil {
		t.Fatal(err)
	}
	stop()

	// A second server on a port that is already taken must fail at once, not later.
	busy := httptest.NewServer(http.NotFoundHandler())
	defer busy.Close()
	taken := strings.TrimPrefix(busy.URL, "http://")
	if _, err := Start(Options{ClientAddr: "127.0.0.1:0", AdminAddr: taken, HostKeyPath: key, APIURL: url}); err == nil ||
		!strings.Contains(err.Error(), "admin") {
		t.Errorf("a busy port must be reported, got %v", err)
	}
}
