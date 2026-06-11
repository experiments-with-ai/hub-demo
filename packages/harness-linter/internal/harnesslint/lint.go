package harnesslint

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const claudeInclude = "@AGENTS.md"

var (
	markdownLinkRE = regexp.MustCompile(`\[[^\]]+\]\(([^)]+)\)`)
)

var forbiddenNestedMarkdownNames = []string{
	"README.md",
	"index.md",
}

type Issue struct {
	Path    string
	Rule    string
	Message string
}

func Lint(root string) ([]Issue, error) {
	cfg, err := loadConfig(root)
	if err != nil {
		return nil, err
	}

	var issues []Issue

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

		dirIssues, err := lintDir(root, path, cfg)
		if err != nil {
			return err
		}

		issues = append(issues, dirIssues...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	execPlanIssues, err := lintExecutionPlans(root, cfg.ignorePatterns)
	if err != nil {
		return nil, err
	}
	issues = append(issues, execPlanIssues...)

	operationalDocIssues, err := lintOperationalDocs(root, cfg.ignorePatterns)
	if err != nil {
		return nil, err
	}
	issues = append(issues, operationalDocIssues...)

	sort.Slice(issues, func(i, j int) bool { return lessIssue(issues[i], issues[j]) })

	return issues, nil
}

func lintDir(root, dir string, cfg config) ([]Issue, error) {
	agentsPath := filepath.Join(dir, "AGENTS.md")
	claudePath := filepath.Join(dir, "CLAUDE.md")
	ignoredAgents := shouldSkipPath(root, agentsPath, cfg.ignorePatterns)
	ignoredClaude := shouldSkipPath(root, claudePath, cfg.ignorePatterns)

	hasAgents, err := lintableFileExists(root, agentsPath, cfg.ignorePatterns)
	if err != nil {
		return nil, err
	}

	hasClaude, err := lintableFileExists(root, claudePath, cfg.ignorePatterns)
	if err != nil {
		return nil, err
	}

	var issues []Issue

	if cfg.pairing && hasAgents && !hasClaude && !ignoredClaude {
		issues = append(issues, Issue{
			Path:    agentsPath,
			Rule:    "agents-missing-claude",
			Message: "AGENTS.md requires sibling CLAUDE.md for agent compatibility",
		})
	}

	if cfg.pairing && hasClaude && !hasAgents && !ignoredAgents {
		issues = append(issues, Issue{
			Path:    claudePath,
			Rule:    "claude-missing-agents",
			Message: "CLAUDE.md requires sibling AGENTS.md as the canonical source",
		})
	}

	if cfg.claudeInclude && hasClaude {
		valid, err := validClaudeInclude(claudePath)
		if err != nil {
			return nil, err
		}
		if !valid {
			issues = append(issues, Issue{
				Path:    claudePath,
				Rule:    "claude-invalid-content",
				Message: `CLAUDE.md must contain only "@AGENTS.md"`,
			})
		}
	}

	if cfg.brokenLinks && hasAgents {
		linkIssues, err := lintAgentLinks(agentsPath)
		if err != nil {
			return nil, err
		}
		issues = append(issues, linkIssues...)
	}

	nestedGuideIssues, err := lintNestedGuideFiles(root, dir, cfg.ignorePatterns)
	if err != nil {
		return nil, err
	}
	issues = append(issues, nestedGuideIssues...)

	return issues, nil
}

func lintNestedGuideFiles(root, dir string, ignorePatterns []string) ([]Issue, error) {
	if filepath.Clean(dir) == filepath.Clean(root) {
		return nil, nil
	}

	entries, err := fsReadDir(dir)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		forbiddenName, ok := forbiddenNestedMarkdownName(entry.Name())
		if !ok {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		if shouldSkipPath(root, path, ignorePatterns) {
			continue
		}

		issues = append(issues, Issue{
			Path:    path,
			Rule:    "nested-guide-file",
			Message: fmt.Sprintf("%s is not allowed outside the repo root; move its directory guidance into AGENTS.md, and if this directory already has AGENTS.md, merge the content there instead of keeping both files", forbiddenName),
		})
	}

	return issues, nil
}

func forbiddenNestedMarkdownName(name string) (string, bool) {
	for _, forbidden := range forbiddenNestedMarkdownNames {
		if strings.EqualFold(name, forbidden) {
			return forbidden, true
		}
	}

	return "", false
}

func validClaudeInclude(path string) (bool, error) {
	content, err := fsReadFile(path)
	if err != nil {
		return false, err
	}

	return strings.TrimSpace(string(content)) == claudeInclude, nil
}

func lintAgentLinks(agentsPath string) ([]Issue, error) {
	content, err := fsReadFile(agentsPath)
	if err != nil {
		return nil, err
	}

	dir := filepath.Dir(agentsPath)
	matches := markdownLinkRE.FindAllStringSubmatch(string(content), -1)

	var issues []Issue
	for _, match := range matches {
		target := normalizeLinkTarget(match[1])
		if target == "" || shouldIgnoreLink(target) {
			continue
		}

		resolved := filepath.Clean(filepath.Join(dir, filepath.FromSlash(target)))
		exists, err := fileExists(resolved)
		if err != nil {
			return nil, err
		}
		if exists {
			continue
		}

		issues = append(issues, Issue{
			Path:    agentsPath,
			Rule:    "agents-broken-link",
			Message: fmt.Sprintf("linked file does not exist: %s", target),
		})
	}

	return issues, nil
}

func normalizeLinkTarget(target string) string {
	target = strings.TrimSpace(target)
	target = strings.Trim(target, "<>")

	if idx := strings.Index(target, "#"); idx >= 0 {
		target = target[:idx]
	}

	return strings.TrimSpace(target)
}

func shouldIgnoreLink(target string) bool {
	return strings.HasPrefix(target, "#") ||
		strings.HasPrefix(target, "http://") ||
		strings.HasPrefix(target, "https://") ||
		strings.HasPrefix(target, "mailto:")
}

func fileExists(path string) (bool, error) {
	info, err := fsStat(path)
	if err == nil {
		return !info.IsDir(), nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func lintableFileExists(root, path string, ignorePatterns []string) (bool, error) {
	if shouldSkipPath(root, path, ignorePatterns) {
		return false, nil
	}

	return fileExists(path)
}

func lessIssue(a, b Issue) bool {
	if a.Path != b.Path {
		return a.Path < b.Path
	}
	if a.Rule != b.Rule {
		return a.Rule < b.Rule
	}
	return a.Message < b.Message
}
