package ui

import (
	"os/exec"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Paksonite/gitnest/v2/internal/gitx"
)

// gitnest runs git without a terminal to ask in, so a server that wants a
// password, an unknown ssh host key or a locked ssh key makes git fail.
// When that happens in a repository, gitnest offers to run git fetch in the
// terminal once: git (or ssh) asks, the credential helper keeps the answer,
// and gitnest's own pull, push and fetch work from then on. fetch changes
// no local branch.

type signInDoneMsg struct {
	label string // what failed: pull, fetch, …; "" when not known
	err   error
}

// offerSignIn asks to sign in when err is git wanting to ask something; it
// reports whether it did.
func (a *App) offerSignIn(label string, err error) (tea.Cmd, bool) {
	kind, host, ok := gitx.SignInNeeded(err)
	if !ok || a.scr != scrRepo || a.rp.dir == "" || a.p != nil {
		return nil, false
	}
	dir, ctx := a.rp.dir, a.ctx
	if host == "" {
		host = "the server"
	}
	run := func() tea.Cmd { return a.signIn(dir, host, label) }
	switch kind {
	case gitx.SignInHostKey:
		a.confirm("ssh doesn't know "+host+"'s key yet, and gitnest can't ask you. Run git fetch in the terminal to check the key and accept it?", run)
		return nil, true
	case gitx.SignInSSHKey:
		a.confirm("ssh has no key "+host+" accepts; a key with a passphrase needs it typed in (or ssh-add). Run git fetch in the terminal so ssh can ask?", run)
		return nil, true
	}
	var helper string
	return a.after(func() (bool, error) {
		helper = gitx.CredentialHelper(ctx, dir)
		return true, nil
	}, func(bool) tea.Cmd {
		a.confirm(signInQuestion(host, helper), run)
		return nil
	}), true
}

// signInQuestion asks to sign in to host over HTTPS, saying whether the
// credential helper will remember it.
func signInQuestion(host, helper string) string {
	q := host + " wants a username and password, and git has none saved. "
	if helper != "" {
		return q + "Sign in in the terminal? git fetch asks once and " + helper + " keeps them, so pull, push and fetch work from then on."
	}
	suggest := "store (or libsecret)"
	if runtime.GOOS == "darwin" {
		suggest = "osxkeychain"
	}
	return q + "No credential helper keeps them either, so git would ask every time: set one up (git config --global credential.helper " +
		suggest + ") first. Sign in in the terminal now anyway?"
}

// signIn runs git fetch in the terminal, where git and ssh can ask.
func (a *App) signIn(dir, host, label string) tea.Cmd {
	note := "gitnest: signing in to " + host + " with git fetch"
	if label != "" {
		note += " (" + label + " failed without it)"
	}
	c := exec.Command("sh", "-c", `printf '\n%s\n\n' "$1" && git fetch`, "sh", note)
	c.Dir = dir
	return tea.Exec(wrapExec{c}, func(err error) tea.Msg { return signInDoneMsg{label: label, err: err} })
}

func (a *App) onSignInDone(m signInDoneMsg) tea.Cmd {
	if m.err != nil {
		a.setToast("sign-in failed: git fetch "+m.err.Error(), true)
		return nil
	}
	again := "try again now"
	if m.label != "" {
		again = m.label + " again now"
	}
	a.setToast("signed in ✓  ·  "+again, false)
	return a.reloadCurrent()
}
