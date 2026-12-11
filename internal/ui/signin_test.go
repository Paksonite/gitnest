package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Paksonite/gitnest/v2/internal/gitx"
)

// A pull that fails because the server wants a password offers to sign in
// in the terminal, naming the server and the helper that keeps the password.
func TestFailedPullOffersSignIn(t *testing.T) {
	global := filepath.Join(t.TempDir(), "gitconfig")
	os.WriteFile(global, []byte("[credential]\n\thelper = osxkeychain\n"), 0o644)
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	sh(t, dir, "init", "-q")

	a := testApp()
	a.scr, a.rp.dir = scrRepo, dir
	err := &gitx.Error{Args: []string{"pull"}, Output: "fatal: could not read Username for 'https://git.example.com': terminal prompts disabled"}
	cmd := a.onOp(opMsg{label: "pull", err: err})
	if !strings.Contains(a.toast, "could not read Username") || a.lastErr == nil {
		t.Errorf("the error itself still shows: toast %q", a.toast)
	}
	drive(t, a, cmd)
	if a.p == nil || !a.p.confirm {
		t.Fatal("no sign-in question")
	}
	if q := a.p.title; !strings.Contains(q, "git.example.com") || !strings.Contains(q, "osxkeychain keeps them") {
		t.Errorf("question: %q", q)
	}

	// Errors that no sign-in fixes ask nothing.
	b := testApp()
	b.scr, b.rp.dir = scrRepo, dir
	b.onOp(opMsg{label: "pull", err: &gitx.Error{Args: []string{"pull"}, Output: "fatal: Not possible to fast-forward, aborting."}})
	if b.p != nil {
		t.Errorf("asked %q", b.p.title)
	}
}

func TestSignInQuestionWithoutHelper(t *testing.T) {
	q := signInQuestion("git.example.com", "")
	if !strings.Contains(q, "git config --global credential.helper") || !strings.Contains(q, "anyway") {
		t.Errorf("no helper: %q", q)
	}
}
