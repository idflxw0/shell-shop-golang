package apiclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDoSendsTheRequestAndDecodesTheAnswer(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotType, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotAuth, gotType = r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type")
		data, _ := io.ReadAll(r.Body)
		gotBody = string(data)
		w.Write([]byte(`{"name":"Keyboard"}`))
	}))
	defer server.Close()

	c := New(server.URL)
	c.SetToken("tok123")

	var out struct{ Name string }
	if err := c.do(context.Background(), "POST", "/things", map[string]int{"qty": 2}, &out); err != nil {
		t.Fatal(err)
	}

	if gotMethod != "POST" || gotPath != "/things" {
		t.Errorf("request line: %s %s", gotMethod, gotPath)
	}
	if gotAuth != "Bearer tok123" {
		t.Errorf("Authorization: got %q", gotAuth)
	}
	if gotType != "application/json" || gotBody != `{"qty":2}` {
		t.Errorf("body %q with content type %q", gotBody, gotType)
	}
	if out.Name != "Keyboard" {
		t.Errorf("decoded answer: %+v", out)
	}
}

func TestDoWithoutTokenOrBodySendsNeitherHeader(t *testing.T) {
	var auth, contentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, contentType = r.Header.Get("Authorization"), r.Header.Get("Content-Type")
		w.Write([]byte(`{}`))
	}))
	defer server.Close()

	var out struct{}
	if err := New(server.URL).do(context.Background(), "GET", "/x", nil, &out); err != nil {
		t.Fatal(err)
	}
	if auth != "" || contentType != "" {
		t.Errorf("a GET before login must send no Authorization (%q) and no Content-Type (%q)", auth, contentType)
	}
}

func TestDoTurnsAFailureIntoAnAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"error":"email already taken"}`))
	}))
	defer server.Close()

	var out struct{}
	err := New(server.URL).do(context.Background(), "POST", "/auth/register", map[string]string{}, &out)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %v (%T), want an *APIError", err, err)
	}
	if apiErr.Status != 409 || apiErr.Message != "email already taken" {
		t.Errorf("got status %d, message %q", apiErr.Status, apiErr.Message)
	}
	if err.Error() != "email already taken" {
		t.Errorf("Error() must be the server's message, got %q", err.Error())
	}
}

func TestDoFallsBackToTheStatusTextWhenTheBodyIsNotAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`<html>Bad gateway</html>`))
	}))
	defer server.Close()

	err := New(server.URL).do(context.Background(), "GET", "/x", nil, nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 502 || apiErr.Message != "Bad Gateway" {
		t.Errorf("got %v", err)
	}
}

func TestDoHandlesAnAnswerWithoutABody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	var out struct{ Name string }
	if err := New(server.URL).do(context.Background(), "POST", "/auth/logout", nil, &out); err != nil {
		t.Errorf("a 204 has no body to decode, got %v", err)
	}
}

func TestDoIgnoresTheAnswerWhenOutIsNil(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not even json`))
	}))
	defer server.Close()

	if err := New(server.URL).do(context.Background(), "GET", "/x", nil, nil); err != nil {
		t.Errorf("got %v", err)
	}
}

func TestDoReportsAnAnswerItCannotDecode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer server.Close()

	var out struct{ Name string }
	if err := New(server.URL).do(context.Background(), "GET", "/x", nil, &out); err == nil {
		t.Error("a successful status with a body that is not JSON must be an error")
	}
}

func TestDoReportsAnUnreachableServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close()

	err := New(url).do(context.Background(), "GET", "/x", nil, nil)
	if err == nil {
		t.Fatal("a connection failure must be an error, not a success")
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		t.Errorf("a network failure is not an APIError: %v", err)
	}
}

func TestDoGivesUpOnASlowServer(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer server.Close()
	defer close(release)

	c := New(server.URL)
	c.http.Timeout = 50 * time.Millisecond

	start := time.Now()
	if err := c.do(context.Background(), "GET", "/x", nil, nil); err == nil {
		t.Error("a request that exceeds the timeout must fail")
	}
	if time.Since(start) > 2*time.Second {
		t.Error("the timeout was not applied")
	}
}

func TestDoStopsWhenTheContextIsCancelled(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer server.Close()
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := New(server.URL).do(ctx, "GET", "/x", nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
}

func TestTokenAccessors(t *testing.T) {
	c := New("http://example.invalid")
	if c.Token() != "" {
		t.Error("a new client has no token")
	}
	c.SetToken("abc")
	if c.Token() != "abc" {
		t.Errorf("got %q", c.Token())
	}
}
