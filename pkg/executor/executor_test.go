package executor

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNormalizeClonePath(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		wantRepoPath  string
		wantClonePath string
		wantErr       bool
	}{
		{
			name:          "plain path",
			input:         "github.com/kenschneider18/dev",
			wantRepoPath:  "github.com/kenschneider18/dev",
			wantClonePath: "https://github.com/kenschneider18/dev",
		},
		{
			name:          "plain path with .git",
			input:         "github.com/kenschneider18/dev.git",
			wantRepoPath:  "github.com/kenschneider18/dev",
			wantClonePath: "https://github.com/kenschneider18/dev",
		},
		{
			name:          "https URL",
			input:         "https://github.com/kenschneider18/dev",
			wantRepoPath:  "github.com/kenschneider18/dev",
			wantClonePath: "https://github.com/kenschneider18/dev",
		},
		{
			name:          "https URL with .git",
			input:         "https://github.com/kenschneider18/dev.git",
			wantRepoPath:  "github.com/kenschneider18/dev",
			wantClonePath: "https://github.com/kenschneider18/dev.git",
		},
		{
			name:          "http URL",
			input:         "http://gitlab.com/group/subgroup/project.git",
			wantRepoPath:  "gitlab.com/group/subgroup/project",
			wantClonePath: "http://gitlab.com/group/subgroup/project.git",
		},
		{
			name:          "bitbucket plain path",
			input:         "bitbucket.org/team/project",
			wantRepoPath:  "bitbucket.org/team/project",
			wantClonePath: "https://bitbucket.org/team/project",
		},
		{
			name:          "gitlab https URL",
			input:         "https://gitlab.com/group/project.git",
			wantRepoPath:  "gitlab.com/group/project",
			wantClonePath: "https://gitlab.com/group/project.git",
		},
		{
			name:          "https URL with token",
			input:         "https://token@gitlab.com/group/project.git",
			wantRepoPath:  "gitlab.com/group/project",
			wantClonePath: "https://token@gitlab.com/group/project.git",
		},
		{
			name:          "ssh URL",
			input:         "git@github.com:kenschneider18/dev.git",
			wantRepoPath:  "github.com/kenschneider18/dev",
			wantClonePath: "git@github.com:kenschneider18/dev.git",
		},
		{
			name:          "ssh URL slash separator",
			input:         "git@github.com/kenschneider18/dev",
			wantRepoPath:  "github.com/kenschneider18/dev",
			wantClonePath: "git@github.com/kenschneider18/dev",
		},
		{
			name:    "invalid https URL missing path",
			input:   "https://github.com",
			wantErr: true,
		},
		{
			name:    "invalid http URL missing path",
			input:   "http://bitbucket.org",
			wantErr: true,
		},
		{
			name:    "invalid ssh URL missing path",
			input:   "git@github.com",
			wantErr: true,
		},
		{
			name:    "invalid plain path",
			input:   "github.com/kenschneider18",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "whitespace only",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "git@ with no content",
			input:   "git@",
			wantErr: true,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			gotRepoPath, gotClonePath, err := normalizeClonePath(test.input)
			if (err != nil) != test.wantErr {
				t.Fatalf("normalizeClonePath() error = %v, wantErr %v", err, test.wantErr)
			}

			if test.wantErr {
				return
			}

			if gotRepoPath != test.wantRepoPath {
				t.Fatalf("normalizeClonePath() repoPath = %q, want %q", gotRepoPath, test.wantRepoPath)
			}

			if gotClonePath != test.wantClonePath {
				t.Fatalf("normalizeClonePath() clonePath = %q, want %q", gotClonePath, test.wantClonePath)
			}
		})
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name        string
		devPath     string
		srcDir      string
		wantWorkDir string
		command     string
		wantErr     bool
	}{
		{
			name:        "valid command sets workDir",
			devPath:     "/home/user/dev",
			srcDir:      "src",
			wantWorkDir: "/home/user/dev/src",
			command:     "get",
		},
		{
			name:        "workDir cleans trailing slash on devPath",
			devPath:     "/opt/devpath/",
			srcDir:      "src",
			wantWorkDir: "/opt/devpath/src",
			command:     "install",
		},
		{
			name:    "invalid command returns error",
			devPath: "/home/user/dev",
			srcDir:  "src",
			command: "invalid",
			wantErr: true,
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			e, err := New("devbin", "bin", test.srcDir, test.devPath, test.command, false, false)
			if (err != nil) != test.wantErr {
				t.Fatalf("New() error = %v, wantErr %v", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if e.workDir != test.wantWorkDir {
				t.Fatalf("New() workDir = %q, want %q", e.workDir, test.wantWorkDir)
			}
			if e.devPath != test.devPath {
				t.Fatalf("New() devPath = %q, want %q", e.devPath, test.devPath)
			}
		})
	}
}

func TestInstallCreatesDevbinBeforeMake(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is unavailable")
	}
	repo := t.TempDir()
	e := &Executor{devPath: t.TempDir(), binDir: "bin", devbinDir: "devbin"}
	bin := filepath.Join(e.devPath, e.binDir)
	if err := os.Mkdir(bin, 0755); err != nil {
		t.Fatal(err)
	}
	// A non-phony target must run even though its directory now exists.
	makefile := "devbin:\n\techo installed > devbin/tool\n"
	if err := os.WriteFile(filepath.Join(repo, "Makefile"), []byte(makefile), 0644); err != nil {
		t.Fatal(err)
	}
	if err := e.install(repo); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(bin, "tool")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo, e.devbinDir)); !os.IsNotExist(err) {
		t.Errorf("expected devbin to be cleaned up, got %v", err)
	}
}

func TestInstallPreservesConflictingFile(t *testing.T) {
	repo := t.TempDir()
	e := &Executor{devbinDir: "devbin"}
	path := filepath.Join(repo, e.devbinDir)
	if err := os.WriteFile(path, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := e.install(repo); err == nil {
		t.Fatal("expected directory creation to fail")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
		t.Fatalf("conflicting file changed: %q, %v", data, err)
	}
}
