package shelly

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakePlug mimics a Shelly Gen2+ plug with digest auth enabled.
func fakePlug(t *testing.T, password string) *httptest.Server {
	t.Helper()
	const realm, nonce = "shellyplugmg3-test", "abc123"
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != statusPath {
			http.NotFound(w, r)
			return
		}
		if password != "" {
			fields := parseChallenge(strings.TrimPrefix(r.Header.Get("Authorization"), "Digest "))
			ha1 := sha256Hex("admin:" + realm + ":" + password)
			ha2 := sha256Hex("GET:" + fields["uri"])
			want := sha256Hex(ha1 + ":" + nonce + ":" + fields["nc"] + ":" + fields["cnonce"] + ":" + fields["qop"] + ":" + ha2)
			if fields["response"] != want {
				w.Header().Set("WWW-Authenticate", `Digest qop="auth", realm="`+realm+`", nonce="`+nonce+`", algorithm=SHA-256`)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}
		w.Write([]byte(`{"id":0,"output":true,"apower":38.3,"voltage":244.3}`))
	}))
}

func TestWattsWithPassword(t *testing.T) {
	srv := fakePlug(t, "secret")
	defer srv.Close()
	w, err := New(srv.URL+"/", "secret").Watts()
	if err != nil || w != 38.3 {
		t.Fatalf("got %v, %v; want 38.3, nil", w, err)
	}
}

func TestWattsWithoutPassword(t *testing.T) {
	srv := fakePlug(t, "")
	defer srv.Close()
	w, err := New(srv.URL, "").Watts()
	if err != nil || w != 38.3 {
		t.Fatalf("got %v, %v; want 38.3, nil", w, err)
	}
}

func TestWattsWrongPassword(t *testing.T) {
	srv := fakePlug(t, "secret")
	defer srv.Close()
	if _, err := New(srv.URL, "wrong").Watts(); err == nil {
		t.Fatal("expected an error for a wrong password")
	}
}

func TestFromEnvUnset(t *testing.T) {
	t.Setenv("SHELLY_URL", "")
	if FromEnv() != nil {
		t.Fatal("expected nil without SHELLY_URL")
	}
}
