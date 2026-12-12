package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"stubber/conn_cfg"
	"testing"
)

func TestCommitAndPush(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	// Isolate from the user's git configuration, and provide an identity for the commit
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "stubber test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.net")
	t.Setenv("GIT_COMMITTER_NAME", "stubber test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.net")

	remote := filepath.Join(t.TempDir(), "remote.git")
	if out, err := exec.Command("git", "init", "--bare", "--quiet", remote).CombinedOutput(); err != nil {
		t.Fatalf("git init --bare: %s", out)
	}
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "README.md"), []byte("# test\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if ce := checkLocalPrerequisites(project); ce != nil {
		t.Fatal(ce.Error())
	}
	ac := conn_cfg.ActiveConnection{ServerType: conn_cfg.ServerTypeForgejo, Auth: conn_cfg.AuthToken, Token: "t"}
	if ce := commitAndPush(project, remote, ac); ce != nil {
		t.Fatal(ce.Error())
	}

	out, err := exec.Command("git", "-C", remote, "log", "--format=%s", initialBranch).CombinedOutput()
	if err != nil {
		t.Fatalf("git log on the remote: %s", out)
	}
	if got := strings.TrimSpace(string(out)); got != initialCommitMessage {
		t.Errorf("remote %s: got commit %q, want %q", initialBranch, got, initialCommitMessage)
	}
	// The credentials must never end up in the project's git config
	cfg, _ := os.ReadFile(filepath.Join(project, ".git", "config"))
	if strings.Contains(string(cfg), "Authorization") {
		t.Error("the push credentials were written in .git/config")
	}
	// A second run must refuse the existing repo
	if ce := checkLocalPrerequisites(project); ce == nil {
		t.Error("expected an error on an existing git repository")
	}
}

func TestCheckSSHURL(t *testing.T) {
	good := []string{"ssh://git@gitserver.com/path", "ssh://git@git.example.net:2222/me/mytool.git", "ssh://host/a/b", "ssh://[::1]:22/me/x"}
	bad := []string{"", "https://gitserver.com/me/x", "git@gitserver.com:me/x.git", "ssh://", "ssh:///path", "ssh://git@host", "ssh://git@host/",
		"ssh://git@host:99999/x", "ssh://git@host:abc/x", "ssh://user:secret@host/x", "ssh://git@host/x?y=1", "ssh://git@host/x#f", "ssh://git@host/a b", " ssh://git@host/x"}
	for _, u := range good {
		if ce := checkSSHURL(u); ce != nil {
			t.Errorf("%q refused: %s", u, ce.Error())
		}
	}
	for _, u := range bad {
		if ce := checkSSHURL(u); ce == nil {
			t.Errorf("%q accepted", u)
		}
	}
}

func TestReplaceOrigin(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	run := func(project string, args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", project}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %s", strings.Join(args, " "), out)
		}
		return strings.TrimSpace(string(out))
	}
	const sshURL = "ssh://git@git.example.net:2222/me/mytool.git"

	// An https origin, with its upstream, is replaced
	project := t.TempDir()
	run(project, "init", "--quiet", "--initial-branch="+initialBranch)
	run(project, "remote", "add", "origin", "https://git.example.net:3000/me/mytool.git")
	run(project, "remote", "add", "backup", "https://backup.example.net/me/mytool.git")
	if ce := replaceOrigin(project, sshURL); ce != nil {
		t.Fatal(ce.Error())
	}
	if got := run(project, "remote", "get-url", "origin"); got != sshURL {
		t.Errorf("origin is %q, want %q", got, sshURL)
	}
	if got := run(project, "remote", "get-url", "backup"); got != "https://backup.example.net/me/mytool.git" {
		t.Errorf("another remote was changed: %q", got)
	}

	// No origin at all: it is created
	bare := t.TempDir()
	run(bare, "init", "--quiet")
	if ce := replaceOrigin(bare, sshURL); ce != nil {
		t.Fatal(ce.Error())
	}
	if got := run(bare, "remote", "get-url", "origin"); got != sshURL {
		t.Errorf("origin is %q, want %q", got, sshURL)
	}
}

func TestGitCredentials(t *testing.T) {
	tests := []struct {
		ac         conn_cfg.ActiveConnection
		user, pass string
	}{
		{conn_cfg.ActiveConnection{ServerType: conn_cfg.ServerTypeGithub, Auth: conn_cfg.AuthToken, Token: "ghp"}, "x-access-token", "ghp"},
		{conn_cfg.ActiveConnection{ServerType: conn_cfg.ServerTypeBitBucket, Auth: conn_cfg.AuthToken, Token: "ATATTx"}, "x-bitbucket-api-token-auth", "ATATTx"},
		{conn_cfg.ActiveConnection{ServerType: conn_cfg.ServerTypeBitBucket, Auth: conn_cfg.AuthToken, Token: "ATCTTx"}, "x-token-auth", "ATCTTx"},
		{conn_cfg.ActiveConnection{ServerType: conn_cfg.ServerTypeForgejo, Auth: conn_cfg.AuthToken, Token: "tk", Username: "jfg"}, "jfg", "tk"},
		{conn_cfg.ActiveConnection{ServerType: conn_cfg.ServerTypeForgejo, Auth: conn_cfg.AuthBasic, Username: "jfg", Password: "pw"}, "jfg", "pw"},
	}
	for _, tt := range tests {
		if u, p := gitCredentials(tt.ac); u != tt.user || p != tt.pass {
			t.Errorf("%s/%v: got %s:%s, want %s:%s", tt.ac.ServerType, tt.ac.Auth, u, p, tt.user, tt.pass)
		}
	}
}
