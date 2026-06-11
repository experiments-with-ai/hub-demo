package harnesslint

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestFixCreatesMissingClaude(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")

	result := runFix(t, root)
	requireAppliedRule(t, result.Applied, "agents-missing-claude")
	requireFileContent(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")
	if len(result.Remaining) != 0 {
		t.Fatalf("expected no remaining issues, got %+v", result.Remaining)
	}
}

func TestFixSortsMultipleAppliedFixes(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "z", "AGENTS.md"), "# Z\n")
	writeFile(t, filepath.Join(root, "a", "AGENTS.md"), "# A\n")

	result := runFix(t, root)
	if len(result.Applied) != 2 {
		t.Fatalf("expected two applied fixes, got %+v", result.Applied)
	}
	if result.Applied[0].Path > result.Applied[1].Path {
		t.Fatalf("expected applied fixes sorted by path, got %+v", result.Applied)
	}
}

func TestFixMissingRootReturnsError(t *testing.T) {
	_, err := Fix(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected missing root error")
	}
}

func TestFixInvalidConfigReturnsError(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"unknown\": true\n}\n")

	_, err := Fix(root)
	if err == nil {
		t.Fatal("expected config error")
	}
}

func TestWriteClaudeIncludeFileReturnsError(t *testing.T) {
	badPath := string([]byte{'b', 'a', 'd', 0})
	if err := writeClaudeIncludeFile(badPath); err == nil {
		t.Fatal("expected write error")
	}
}

func TestFixErrorHooks(t *testing.T) {
	boom := errors.New("boom")

	t.Run("skips ignored directory", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, configFileName), "{\n  \"files\": {\n    \"ignore\": [\"ignored/**\"]\n  }\n}\n")
		writeFile(t, filepath.Join(root, "ignored", "AGENTS.md"), "# Ignored\n")
		result := runFix(t, root)
		if len(result.Applied) != 0 || len(result.Remaining) != 0 {
			t.Fatalf("expected no fixes or issues, got %+v", result)
		}
	})

	t.Run("write error from fixDir", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")
		fsWriteFile = func(string, []byte, os.FileMode) error { return boom }
		if _, err := Fix(root); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("fix dir stat agents error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		fsStat = func(path string) (os.FileInfo, error) {
			if filepath.Base(path) == "AGENTS.md" {
				return nil, boom
			}
			return os.Stat(path)
		}
		if _, err := fixDir(root, root, config{pairing: true}); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("fix dir stat claude error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		fsStat = func(path string) (os.FileInfo, error) {
			if filepath.Base(path) == "CLAUDE.md" {
				return nil, boom
			}
			return os.Stat(path)
		}
		if _, err := fixDir(root, root, config{pairing: true}); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("remaining lint error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		calls := 0
		fsWalkDir = func(root string, fn fs.WalkDirFunc) error {
			calls++
			if calls == 2 {
				return boom
			}
			return filepath.WalkDir(root, fn)
		}
		if _, err := Fix(root); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})
}

func TestLessAppliedFix(t *testing.T) {
	if !lessAppliedFix(AppliedFix{Path: "a"}, AppliedFix{Path: "b"}) {
		t.Fatal("expected path comparison")
	}
	if !lessAppliedFix(AppliedFix{Path: "a", Rule: "a"}, AppliedFix{Path: "a", Rule: "b"}) {
		t.Fatal("expected rule comparison")
	}
	if !lessAppliedFix(AppliedFix{Path: "a", Rule: "a", Message: "a"}, AppliedFix{Path: "a", Rule: "a", Message: "b"}) {
		t.Fatal("expected message comparison")
	}
}

func withFilesystemHooks(t *testing.T) {
	t.Helper()
	oldReadFile := fsReadFile
	oldReadDir := fsReadDir
	oldStat := fsStat
	oldWriteFile := fsWriteFile
	oldWalkDir := fsWalkDir
	oldRel := fsRel
	t.Cleanup(func() {
		fsReadFile = oldReadFile
		fsReadDir = oldReadDir
		fsStat = oldStat
		fsWriteFile = oldWriteFile
		fsWalkDir = oldWalkDir
		fsRel = oldRel
	})
}

func TestFixLeavesInvalidClaudeContentAsRemainingIssue(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), "wrong\n")

	result := runFix(t, root)
	if len(result.Applied) != 0 {
		t.Fatalf("expected no applied fixes, got %+v", result.Applied)
	}
	requireRemainingRule(t, result.Remaining, "claude-invalid-content")
}

func TestFixLeavesMissingAgentsAsRemainingIssue(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	result := runFix(t, root)
	if len(result.Applied) != 0 {
		t.Fatalf("expected no applied fixes, got %+v", result.Applied)
	}
	requireRemainingRule(t, result.Remaining, "claude-missing-agents")
}

func TestFixLeavesBrokenLinksAsRemainingIssue(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "AGENTS.md"), "- [Missing](docs/missing.md)\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	result := runFix(t, root)
	if len(result.Applied) != 0 {
		t.Fatalf("expected no applied fixes, got %+v", result.Applied)
	}
	requireRemainingRule(t, result.Remaining, "agents-broken-link")
}

func TestFixRespectsIgnoredClaudePath(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"files\": {\n    \"ignore\": [\"CLAUDE.md\"]\n  }\n}\n")
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")

	result := runFix(t, root)
	if len(result.Applied) != 0 {
		t.Fatalf("expected no applied fixes, got %+v", result.Applied)
	}
	if len(result.Remaining) != 0 {
		t.Fatalf("expected no remaining issues, got %+v", result.Remaining)
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Fatalf("expected CLAUDE.md to remain absent, stat err=%v", err)
	}
}

func runFix(t *testing.T, root string) FixResult {
	t.Helper()

	result, err := Fix(root)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func requireAppliedRule(t *testing.T, fixes []AppliedFix, rule string) {
	t.Helper()

	for _, fix := range fixes {
		if fix.Rule == rule {
			return
		}
	}

	t.Fatalf("expected applied rule %q in %+v", rule, fixes)
}

func requireRemainingRule(t *testing.T, issues []Issue, rule string) {
	t.Helper()

	for _, issue := range issues {
		if issue.Rule == rule {
			return
		}
	}

	t.Fatalf("expected remaining rule %q in %+v", rule, issues)
}

func requireFileContent(t *testing.T, path, want string) {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != want {
		t.Fatalf("unexpected file content in %s: got %q want %q", path, string(content), want)
	}
}
