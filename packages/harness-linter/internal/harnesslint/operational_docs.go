package harnesslint

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var inlineCodeRE = regexp.MustCompile("`([^`\\n]+)`")

func lintOperationalDocs(root string, ignorePatterns []string) ([]Issue, error) {
	var issues []Issue

	err := fsWalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if d.IsDir() {
			if shouldSkipPath(root, path, ignorePatterns) {
				return filepath.SkipDir
			}
			return nil
		}

		if shouldSkipPath(root, path, ignorePatterns) || !isOperationalDoc(root, path) {
			return nil
		}

		docIssues, err := lintOperationalDocPaths(root, path)
		if err != nil {
			return err
		}
		issues = append(issues, docIssues...)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(issues, func(i, j int) bool { return lessIssue(issues[i], issues[j]) })

	return issues, nil
}

func isOperationalDoc(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}

	rel = filepath.ToSlash(rel)
	base := filepath.Base(path)

	if rel == "README.md" {
		return true
	}
	if base == "AGENTS.md" || base == "CLAUDE.md" {
		return true
	}

	return strings.HasPrefix(rel, "docs/workflow/") && strings.HasSuffix(rel, ".md")
}

func lintOperationalDocPaths(root, docPath string) ([]Issue, error) {
	content, err := fsReadFile(docPath)
	if err != nil {
		return nil, err
	}

	targets := collectOperationalDocTargets(string(content))
	var issues []Issue
	for _, target := range targets {
		if !operationalDocTargetExists(root, docPath, target) {
			issues = append(issues, Issue{
				Path:    docPath,
				Rule:    "operational-doc-broken-path",
				Message: fmt.Sprintf("operational doc references a path that does not exist: %s", target),
			})
		}
	}

	return issues, nil
}

func collectOperationalDocTargets(content string) []string {
	seen := make(map[string]struct{})
	var targets []string

	for _, match := range inlineCodeRE.FindAllStringSubmatch(content, -1) {
		target := normalizeCodePathTarget(match[1])
		if target == "" || !looksLikePathReference(target) {
			continue
		}
		if _, ok := seen[target]; ok {
			continue
		}
		seen[target] = struct{}{}
		targets = append(targets, target)
	}

	sort.Strings(targets)
	return targets
}

func normalizeCodePathTarget(target string) string {
	target = strings.TrimSpace(target)
	target = strings.TrimSuffix(target, "/")
	target = strings.TrimRight(target, ".,:;")
	return strings.TrimSpace(target)
}

func looksLikePathReference(target string) bool {
	if strings.HasPrefix(target, "@") || strings.Contains(target, "NNN-") {
		return false
	}
	if strings.Contains(target, " ") || strings.Contains(target, "\t") {
		return false
	}
	if base := filepath.Base(target); strings.HasPrefix(base, ".env") {
		return false
	}
	if !strings.Contains(target, "/") && !strings.HasSuffix(target, ".md") {
		return false
	}

	for _, prefix := range []string{"docs/", "apps/", "packages/", ".github/", "ARCHITECTURE.md", "README.md", "Makefile", "docker-compose.backend.yml", "harnesslint.json"} {
		if target == prefix || strings.HasPrefix(target, prefix) {
			return true
		}
	}

	return strings.HasSuffix(target, ".md") || strings.HasSuffix(target, ".json") || strings.HasSuffix(target, ".yml") || strings.HasSuffix(target, ".yaml")
}

func operationalDocTargetExists(root, docPath, target string) bool {
	candidates := []string{
		filepath.Join(filepath.Dir(docPath), filepath.FromSlash(target)),
		filepath.Join(root, filepath.FromSlash(target)),
	}

	for _, candidate := range candidates {
		info, err := fsStat(filepath.Clean(candidate))
		if err == nil && (info.Mode().IsRegular() || info.IsDir()) {
			return true
		}
	}

	return false
}
