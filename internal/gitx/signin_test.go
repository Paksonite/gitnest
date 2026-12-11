package gitx

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A server that wants a password: git, which gitnest runs without a
// terminal to ask in, fails, and SignInNeeded says so and names the server.
func TestSignInNeededHTTPS(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	dir := newRepo(t)
	git(t, dir, "remote", "add", "origin", srv.URL+"/team/app.git")
	err := Fetch(context.Background(), dir)
	if err == nil {
		t.Fatal("fetch from a server that wants a password succeeded")
	}
	kind, host, ok := SignInNeeded(err)
	if !ok || kind != SignInPassword || host != strings.TrimPrefix(srv.URL, "http://") {
		t.Errorf("SignInNeeded = %q %q %v for %v", kind, host, ok, err)
	}
}

func TestSignInNeeded(t *testing.T) {
	for _, c := range []struct {
		out, kind, host string
	}{
		{"fatal: could not read Username for 'https://git.example.com': terminal prompts disabled", SignInPassword, "git.example.com"},
		{"fatal: could not read Password for 'https://ann@git.example.com': terminal prompts disabled", SignInPassword, "git.example.com"},
		{"Host key verification failed.\nfatal: Could not read from remote repository.", SignInHostKey, ""},
		{"git@example.com: Permission denied (publickey).\nfatal: Could not read from remote repository.", SignInSSHKey, ""},
		{"fatal: repository 'https://example.com/x.git/' not found", "", ""},
	} {
		kind, host, ok := SignInNeeded(&Error{Args: []string{"fetch"}, Output: c.out})
		if kind != c.kind || host != c.host || ok != (c.kind != "") {
			t.Errorf("%q: %q %q %v", c.out, kind, host, ok)
		}
	}
	if _, _, ok := SignInNeeded(errors.New("could not read Username for 'x'")); ok {
		t.Error("only git's own errors count")
	}
}

func TestCredentialHelper(t *testing.T) {
	dir := newRepo(t)
	if h := CredentialHelper(context.Background(), dir); h != "" {
		t.Errorf("none set: %q", h)
	}
	git(t, dir, "config", "--add", "credential.helper", "cache")
	git(t, dir, "config", "--add", "credential.helper", "store")
	if h := CredentialHelper(context.Background(), dir); h != "store" {
		t.Errorf("helper %q, want the last one", h)
	}
}
