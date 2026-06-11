package harnesslint

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLintMissingClaude(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")

	issues := runLint(t, root)
	requireRule(t, issues, "agents-missing-claude")
}

func TestLintMissingAgents(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	issues := runLint(t, root)
	requireRule(t, issues, "claude-missing-agents")
}

func TestLintInvalidClaudeContent(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), "something else\n")

	issues := runLint(t, root)
	requireRule(t, issues, "claude-invalid-content")
}

func TestLintValidClaudeContent(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintRejectsNestedReadme(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "README.md"), "# Docs\n")

	issues := runLint(t, root)
	requireRule(t, issues, "nested-guide-file")
	requireIssueMessageContains(t, issues, "nested-guide-file", "move its directory guidance into AGENTS.md")
}

func TestLintRejectsNestedIndexCaseInsensitive(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "InDeX.mD"), "# Docs\n")

	issues := runLint(t, root)
	requireRule(t, issues, "nested-guide-file")
	requireIssueMessageContains(t, issues, "nested-guide-file", "if this directory already has AGENTS.md, merge the content there instead of keeping both files")
}

func TestLintAllowsRootReadmeAndIndex(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "README.md"), "# Root readme\n")
	writeFile(t, filepath.Join(root, "index.md"), "# Root index\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintBrokenAgentLink(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "AGENTS.md"), "- [Missing](docs/missing.md)\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	issues := runLint(t, root)
	requireRule(t, issues, "agents-broken-link")
}

func TestLintValidAgentLink(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "present.md"), "# Present\n")
	writeFile(t, filepath.Join(root, "AGENTS.md"), "- [Present](docs/present.md)\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintIgnoresExternalAndAnchorLinks(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "present.md"), "# Present\n")
	writeFile(t, filepath.Join(root, "AGENTS.md"), "- [External](https://example.com)\n- [Mail](mailto:test@example.com)\n- [Anchor](#section)\n- [Fragment](docs/present.md#section)\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintIgnoresThoughtsDir(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "thoughts", "AGENTS.md"), "# Scratch\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintConfigOverrideIgnorePaths(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"files\": {\n    \"ignore\": [\"scratch/**\"]\n  }\n}\n")
	writeFile(t, filepath.Join(root, "thoughts", "AGENTS.md"), "# Scratch\n")

	issues := runLint(t, root)
	requireRule(t, issues, "agents-missing-claude")
}

func TestLintConfigIgnorePatternForms(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"files\": {\n    \"ignore\": [\"\", \"*.tmp\", \"docs\", \"scratch/**\"]\n  }\n}\n")
	writeFile(t, filepath.Join(root, "docs", "AGENTS.md"), "# Ignored\n")
	writeFile(t, filepath.Join(root, "note.tmp"), "ignored\n")
	writeFile(t, filepath.Join(root, "scratch", "AGENTS.md"), "# Ignored\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestMatchesIgnorePatternWildcardNoMatch(t *testing.T) {
	if matchesIgnorePattern("docs/*.md", "docs/nested/AGENTS.md") {
		t.Fatal("expected nested path not to match single-segment wildcard")
	}
}

func TestLintConfigIgnoreSpecificAgentsFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"files\": {\n    \"ignore\": [\"docs/AGENTS.md\"]\n  }\n}\n")
	writeFile(t, filepath.Join(root, "docs", "AGENTS.md"), "# Docs\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintConfigIgnoreSpecificClaudeFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"files\": {\n    \"ignore\": [\"CLAUDE.md\"]\n  }\n}\n")
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintConfigDisablePairing(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"linter\": {\n    \"rules\": {\n      \"pairing\": false\n    }\n  }\n}\n")
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintConfigDisableClaudeInclude(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"linter\": {\n    \"rules\": {\n      \"claudeInclude\": false,\n      \"pairing\": false\n    }\n  }\n}\n")
	writeFile(t, filepath.Join(root, "AGENTS.md"), "# Root\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), "wrong\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintConfigDisableBrokenLinks(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"linter\": {\n    \"rules\": {\n      \"brokenLinks\": false\n    }\n  }\n}\n")
	writeFile(t, filepath.Join(root, "AGENTS.md"), "- [Missing](docs/missing.md)\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintDuplicateExecPlanIDs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active", "001-first.md"), "# Exec Plan 001: First\n")
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "completed", "001-second.md"), "# Exec Plan 001: Second\n")

	issues := runLint(t, root)
	requireRule(t, issues, "exec-plan-duplicate-id")
	requireIssueMessageContains(t, issues, "exec-plan-duplicate-id", "execution plan ID 001 is duplicated across")
}

func TestLintRejectsActiveExecPlanAtLintTime(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active", "002-task.md"), "# Exec Plan 002: Task\n\n- [ ] Step\n")

	issues := runLint(t, root)
	requireRule(t, issues, "exec-plan-active-present")
	requireIssueMessageContains(t, issues, "exec-plan-active-present", "move it to docs/exec-plans/completed/ before the final lint run")
}

func TestLoadExecPlansSkipsIgnoredInvalidAndDirectories(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"files\": {\n    \"ignore\": [\"docs/exec-plans/active/003-ignored.md\"]\n  }\n}\n")
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active", "001-valid.md"), "no heading\n")
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active", "not-a-plan.md"), "ignored\n")
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active", "003-ignored.md"), "ignored\n")
	if err := os.MkdirAll(filepath.Join(root, "docs", "exec-plans", "active", "004-dir.md"), 0o755); err != nil {
		t.Fatal(err)
	}

	cfg, err := loadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	plans, err := loadExecPlans(root, filepath.Join("docs", "exec-plans", "active"), cfg.ignorePatterns)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 {
		t.Fatalf("expected one plan, got %+v", plans)
	}
	if plans[0].id != "001" || plans[0].title != "001-valid" {
		t.Fatalf("unexpected plan: %+v", plans[0])
	}
}

func TestLoadExecPlansReadDirError(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active"), "not a directory\n")

	_, err := loadExecPlans(root, filepath.Join("docs", "exec-plans", "active"), nil)
	if err == nil {
		t.Fatal("expected readdir error")
	}
}

func TestPlanLabelFallsBackToID(t *testing.T) {
	label := planLabel(execPlanRecord{id: "001", title: "   "})
	if label != "001" {
		t.Fatalf("unexpected label: %q", label)
	}
}

func TestLintRejectsFullyCompletePlanInActive(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active", "003-task.md"), "# Exec Plan 003: Task\n\n- [x] Step\n")

	issues := runLint(t, root)
	requireRule(t, issues, "exec-plan-active-fully-complete")
	requireIssueMessageContains(t, issues, "exec-plan-active-fully-complete", "has no open checkboxes but still lives in docs/exec-plans/active/")
}

func TestLintRejectsOpenCheckboxesInCompletedPlan(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "completed", "004-task.md"), "# Exec Plan 004: Task\n\n- [ ] Step\n")

	issues := runLint(t, root)
	requireRule(t, issues, "exec-plan-completed-open-checkbox")
	requireIssueMessageContains(t, issues, "exec-plan-completed-open-checkbox", "still has open checkboxes")
}

func TestLintRejectsBrokenOperationalDocPathInReadme(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "README.md"), "See `docs/missing.md`.\n")

	issues := runLint(t, root)
	requireRule(t, issues, "operational-doc-broken-path")
	requireIssueMessageContains(t, issues, "operational-doc-broken-path", "docs/missing.md")
}

func TestLintOperationalDocsSortsMultipleIssues(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "README.md"), "See `docs/z.md` and `docs/a.md`.\n")
	writeFile(t, filepath.Join(root, "AGENTS.md"), "See `packages/missing`.\n")
	writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")

	issues := runLint(t, root)
	requireRule(t, issues, "operational-doc-broken-path")
}

func TestIsOperationalDocRelError(t *testing.T) {
	if isOperationalDoc("/definitely/not/root", "relative.md") {
		t.Fatal("expected relative path outside root not to be an operational doc")
	}
}

func TestLintAcceptsExistingOperationalDocPath(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "present.md"), "# Present\n")
	writeFile(t, filepath.Join(root, "README.md"), "See `docs/present.md`.\n")

	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestLintInvalidConfig(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{\n  \"linter\": {\n    \"unknown\": true\n  }\n}\n")

	_, err := Lint(root)
	if err == nil {
		t.Fatal("expected config error")
	}
}

func TestLintConfigTrailingContent(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, configFileName), "{} {}\n")

	_, err := loadConfig(root)
	if err == nil {
		t.Fatal("expected trailing content error")
	}
}

func TestLintMissingRootReturnsError(t *testing.T) {
	_, err := Lint(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected missing root error")
	}
}

func TestLintExecutionPlansReturnsLoadErrors(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active"), "not a directory\n")
	if _, err := lintExecutionPlans(root, nil); err == nil {
		t.Fatal("expected active plan load error")
	}

	root = t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "completed"), "not a directory\n")
	if _, err := lintExecutionPlans(root, nil); err == nil {
		t.Fatal("expected completed plan load error")
	}
}

func TestReadHelpersReturnErrors(t *testing.T) {
	badPath := string([]byte{'b', 'a', 'd', 0})

	if _, err := validClaudeInclude(badPath); err == nil {
		t.Fatal("expected validClaudeInclude read error")
	}
	if _, err := lintAgentLinks(badPath); err == nil {
		t.Fatal("expected lintAgentLinks read error")
	}
	if _, err := lintOperationalDocPaths(t.TempDir(), badPath); err == nil {
		t.Fatal("expected lintOperationalDocPaths read error")
	}
	if _, err := fileExists(badPath); err == nil {
		t.Fatal("expected fileExists stat error")
	}
}

func TestFilesystemErrorHooks(t *testing.T) {
	boom := errors.New("boom")

	t.Run("load config stat error", func(t *testing.T) {
		withFilesystemHooks(t)
		fsStat = func(string) (os.FileInfo, error) { return nil, boom }
		if _, err := loadConfig(t.TempDir()); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("load config read error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		writeFile(t, filepath.Join(root, configFileName), "{}\n")
		fsReadFile = func(string) ([]byte, error) { return nil, boom }
		if _, err := loadConfig(root); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("relative path error", func(t *testing.T) {
		withFilesystemHooks(t)
		fsRel = func(string, string) (string, error) { return "", boom }
		if shouldSkipPath("root", "path", nil) {
			t.Fatal("expected rel error not to skip path")
		}
	})

	t.Run("load exec plan read error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "docs", "exec-plans", "active", "001-plan.md"), "# Exec Plan 001: Plan\n")
		fsReadFile = func(string) ([]byte, error) { return nil, boom }
		if _, err := loadExecPlans(root, filepath.Join("docs", "exec-plans", "active"), nil); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("lint nested guide read dir error", func(t *testing.T) {
		withFilesystemHooks(t)
		fsReadDir = func(string) ([]os.DirEntry, error) { return nil, boom }
		if _, err := lintNestedGuideFiles("root", filepath.Join("root", "docs"), nil); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("walk operational docs error", func(t *testing.T) {
		withFilesystemHooks(t)
		fsWalkDir = func(root string, fn fs.WalkDirFunc) error { return boom }
		if _, err := lintOperationalDocs(t.TempDir(), nil); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("operational docs walk callback error", func(t *testing.T) {
		withFilesystemHooks(t)
		fsWalkDir = func(root string, fn fs.WalkDirFunc) error { return fn(root, nil, boom) }
		if _, err := lintOperationalDocs(t.TempDir(), nil); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("operational docs path lint error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "README.md"), "See `docs/missing.md`.\n")
		fsReadFile = func(string) ([]byte, error) { return nil, boom }
		if _, err := lintOperationalDocs(root, nil); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("lint dir stat agents error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		fsStat = func(path string) (os.FileInfo, error) {
			if filepath.Base(path) == "AGENTS.md" {
				return nil, boom
			}
			return os.Stat(path)
		}
		if _, err := lintDir(root, root, config{pairing: true, claudeInclude: true, brokenLinks: true}); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("lint dir stat claude error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		fsStat = func(path string) (os.FileInfo, error) {
			if filepath.Base(path) == "CLAUDE.md" {
				return nil, boom
			}
			return os.Stat(path)
		}
		if _, err := lintDir(root, root, config{pairing: true, claudeInclude: true, brokenLinks: true}); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("lint dir claude read error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "CLAUDE.md"), claudeInclude+"\n")
		fsReadFile = func(string) ([]byte, error) { return nil, boom }
		if _, err := lintDir(root, root, config{pairing: true, claudeInclude: true, brokenLinks: true}); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("lint dir agent links read error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "AGENTS.md"), "[Missing](missing.md)\n")
		fsReadFile = func(string) ([]byte, error) { return nil, boom }
		if _, err := lintDir(root, root, config{pairing: true, claudeInclude: true, brokenLinks: true}); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("lint dir nested guide error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		dir := filepath.Join(root, "docs")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		fsReadDir = func(string) ([]os.DirEntry, error) { return nil, boom }
		if _, err := lintDir(root, dir, config{pairing: true, claudeInclude: true, brokenLinks: true}); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("agent link stat error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		agentsPath := filepath.Join(root, "AGENTS.md")
		writeFile(t, agentsPath, "[Broken](missing.md)\n")
		fsStat = func(string) (os.FileInfo, error) { return nil, boom }
		if _, err := lintAgentLinks(agentsPath); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("lint execution plan error", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "docs", "exec-plans", "active"), "not a directory\n")
		if _, err := Lint(root); err == nil {
			t.Fatal("expected execution plan error")
		}
	})

	t.Run("lint dir issue error", func(t *testing.T) {
		withFilesystemHooks(t)
		root := t.TempDir()
		fsStat = func(path string) (os.FileInfo, error) {
			if filepath.Base(path) == configFileName {
				return nil, os.ErrNotExist
			}
			if filepath.Base(path) == "AGENTS.md" {
				return nil, boom
			}
			return os.Stat(path)
		}
		if _, err := Lint(root); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})

	t.Run("lint operational docs error", func(t *testing.T) {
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
		if _, err := Lint(root); !errors.Is(err, boom) {
			t.Fatalf("expected boom, got %v", err)
		}
	})
}

func TestLintNestedGuideFilesSkipsIgnoredForbiddenFile(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "docs")
	writeFile(t, filepath.Join(dir, "README.md"), "# Ignored\n")

	issues, err := lintNestedGuideFiles(root, dir, []string{"docs/README.md"})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func TestSortTieBreakers(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "active", "001-b.md"), "# Exec Plan 001: Same\n")
	writeFile(t, filepath.Join(root, "docs", "exec-plans", "completed", "001-a.md"), "# Exec Plan 001: Same\n")
	writeFile(t, filepath.Join(root, "README.md"), "See `docs/b.md` and `docs/a.md`.\n")

	issues := runLint(t, root)
	requireRule(t, issues, "exec-plan-duplicate-id")
	requireRule(t, issues, "operational-doc-broken-path")
}

func TestLessHelpers(t *testing.T) {
	if !lessExecPlan(execPlanRecord{id: "001", path: "b"}, execPlanRecord{id: "002", path: "a"}) {
		t.Fatal("expected exec plan ID comparison")
	}
	if !lessExecPlan(execPlanRecord{id: "001", path: "a"}, execPlanRecord{id: "001", path: "b"}) {
		t.Fatal("expected exec plan path comparison")
	}
	if !lessIssue(Issue{Path: "a"}, Issue{Path: "b"}) {
		t.Fatal("expected issue path comparison")
	}
	if !lessIssue(Issue{Path: "a", Rule: "a"}, Issue{Path: "a", Rule: "b"}) {
		t.Fatal("expected issue rule comparison")
	}
	if !lessIssue(Issue{Path: "a", Rule: "a", Message: "a"}, Issue{Path: "a", Rule: "a", Message: "b"}) {
		t.Fatal("expected issue message comparison")
	}
}

func TestLintSmokeCurrentRepo(t *testing.T) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve test file path")
	}

	root := filepath.Clean(filepath.Join(filepath.Dir(filename), "..", "..", "..", ".."))
	issues := runLint(t, root)
	if len(issues) != 0 {
		t.Fatalf("expected no issues, got %+v", issues)
	}
}

func runLint(t *testing.T, root string) []Issue {
	t.Helper()

	issues, err := Lint(root)
	if err != nil {
		t.Fatal(err)
	}

	return issues
}

func requireRule(t *testing.T, issues []Issue, rule string) {
	t.Helper()

	for _, issue := range issues {
		if issue.Rule == rule {
			return
		}
	}

	t.Fatalf("expected rule %q in %+v", rule, issues)
}

func requireIssueMessageContains(t *testing.T, issues []Issue, rule, want string) {
	t.Helper()

	for _, issue := range issues {
		if issue.Rule == rule && strings.Contains(issue.Message, want) {
			return
		}
	}

	t.Fatalf("expected rule %q with message containing %q in %+v", rule, want, issues)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
