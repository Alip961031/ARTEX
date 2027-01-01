package server

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequireSecureTransport(t *testing.T) {
	s := &Server{trustedProxies: mustTrusted(t, "10.0.0.2/32")}
	for _, tc := range []struct {
		name, peer, proto, forwarded string
		tls                          bool
		want                         int
	}{
		{"local IPv4", "127.0.0.1:1234", "", "", false, http.StatusNoContent},
		{"local IPv6", "[::1]:1234", "", "", false, http.StatusNoContent},
		{"remote HTTP", "192.0.2.1:1234", "", "", false, http.StatusForbidden},
		{"invalid peer", "unknown", "", "", false, http.StatusForbidden},
		{"remote TLS", "192.0.2.1:1234", "", "", true, http.StatusNoContent},
		{"untrusted HTTPS claim", "192.0.2.1:1234", "https", "", false, http.StatusForbidden},
		{"local forwarded HTTP", "127.0.0.1:1234", "http", "192.0.2.1", false, http.StatusForbidden},
		{"trusted HTTPS proxy", "10.0.0.2:1234", "https", "192.0.2.1", false, http.StatusNoContent},
		{"trusted HTTP proxy", "10.0.0.2:1234", "http", "192.0.2.1", false, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
			r.RemoteAddr = tc.peer
			if tc.proto != "" {
				r.Header.Set("X-Forwarded-Proto", tc.proto)
			}

			if tc.forwarded != "" {
				r.Header.Set("X-Forwarded-For", tc.forwarded)
			}
			if tc.tls {
				r.TLS = &tls.ConnectionState{}
			}
			w := httptest.NewRecorder()
			s.requireSecureTransport(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})).ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestHandlerEnforcesTransport(t *testing.T) {
	s := &Server{}
	for _, tc := range []struct {
		name, peer string
		tls        bool
		want       int
	}{
		{"remote HTTP", "192.0.2.1:1234", false, http.StatusForbidden},
		{"loopback HTTP", "127.0.0.1:1234", false, http.StatusOK},
		{"remote HTTPS", "192.0.2.1:1234", true, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/health", nil)
			r.RemoteAddr = tc.peer
			if tc.tls {
				r.TLS = &tls.ConnectionState{}
			}
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}

type unreadTransportBody struct{}

func (unreadTransportBody) Read([]byte) (int, error) {
	panic("plaintext request body was read")
}

func (unreadTransportBody) Close() error { return nil }

func TestHandlerRejectsPlaintextBeforeReadingCredentials(t *testing.T) {
	s := &Server{}
	r := httptest.NewRequest(http.MethodPost, "/api/auth/login", unreadTransportBody{})
	r.RemoteAddr = "192.0.2.1:1234"
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", w.Code)
	}
}

func TestHTTPSHandlerSessionRevocation(t *testing.T) {
	s := &Server{jwtKey: []byte("0123456789abcdef0123456789abcdef"), sessions: newMemSessions()}
	token, err := testSessionJWT(s)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewTLSServer(s.Handler())
	defer ts.Close()
	call := func(method, path, token string, want int) {
		t.Helper()
		req, err := http.NewRequest(method, ts.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s %s: status = %d, want %d", method, path, res.StatusCode, want)
		}
	}
	call(http.MethodGet, "/api/me", token, http.StatusOK)
	legacy, err := signJWT(s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	call(http.MethodGet, "/api/me", legacy, http.StatusUnauthorized)
	call(http.MethodPost, "/api/auth/logout", token, http.StatusNoContent)
	call(http.MethodGet, "/api/me", token, http.StatusUnauthorized)
}

func TestHandlerSharedBrowserCannotBeEnabled(t *testing.T) {
	s := &Server{jwtKey: []byte("0123456789abcdef0123456789abcdef"), sessions: newMemSessions()}
	WithSharedBrowser(true)(s)
	token, err := testSessionJWT(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/browser/start", "/api/browser/control", "/api/browser/input", "/api/browser/stream"} {
		method := http.MethodPost
		if path == "/api/browser/stream" {
			method = http.MethodGet
		}
		r := httptest.NewRequest(method, "https://panel.example"+path, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "process isolation") {
			t.Fatalf("%s: status = %d, body = %s", path, w.Code, w.Body.String())
		}
	}
}
