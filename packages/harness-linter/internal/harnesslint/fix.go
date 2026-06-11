package harnesslint

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
)

type AppliedFix struct {
	Path    string
	Rule    string
	Message string
}

type FixResult struct {
	Applied   []AppliedFix
	Remaining []Issue
}

func Fix(root string) (FixResult, error) {
	cfg, err := loadConfig(root)
	if err != nil {
		return FixResult{}, err
	}

	var applied []AppliedFix

	err = fsWalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if !d.IsDir() {
			return nil
		}

		if shouldSkipPath(root, path, cfg.ignorePatterns) {
			return filepath.SkipDir
		}

		dirFixes, err := fixDir(root, path, cfg)
		if err != nil {
			return err
		}

		applied = append(applied, dirFixes...)
		return nil
	})
	if err != nil {
		return FixResult{}, err
	}

	sort.Slice(applied, func(i, j int) bool { return lessAppliedFix(applied[i], applied[j]) })

	remaining, err := Lint(root)
	if err != nil {
		return FixResult{}, err
	}

	return FixResult{Applied: applied, Remaining: remaining}, nil
}

func fixDir(root, dir string, cfg config) ([]AppliedFix, error) {
	agentsPath := filepath.Join(dir, "AGENTS.md")
	claudePath := filepath.Join(dir, "CLAUDE.md")
	ignoredClaude := shouldSkipPath(root, claudePath, cfg.ignorePatterns)

	hasAgents, err := lintableFileExists(root, agentsPath, cfg.ignorePatterns)
	if err != nil {
		return nil, err
	}

	hasClaude, err := lintableFileExists(root, claudePath, cfg.ignorePatterns)
	if err != nil {
		return nil, err
	}

	var applied []AppliedFix

	if cfg.pairing && hasAgents && !hasClaude && !ignoredClaude {
		if err := writeClaudeIncludeFile(claudePath); err != nil {
			return nil, err
		}
		applied = append(applied, AppliedFix{
			Path:    claudePath,
			Rule:    "agents-missing-claude",
			Message: "created CLAUDE.md with canonical include",
		})
		hasClaude = true
	}

	return applied, nil
}

func writeClaudeIncludeFile(path string) error {
	content := []byte(fmt.Sprintf("%s\n", claudeInclude))
	if err := fsWriteFile(path, content, 0o644); err != nil {
		return err
	}

	return nil
}

func lessAppliedFix(a, b AppliedFix) bool {
	if a.Path != b.Path {
		return a.Path < b.Path
	}
	if a.Rule != b.Rule {
		return a.Rule < b.Rule
	}
	return a.Message < b.Message
}
