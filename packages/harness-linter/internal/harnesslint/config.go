package harnesslint

import (
	"encoding/json"
	"fmt"
	"io"
	pathpkg "path"
	"path/filepath"
	"strings"
)

const configFileName = "harnesslint.json"

var defaultIgnorePatterns = []string{
	".git/**",
	"thoughts/**",
	"vendor/**",
	"bin/**",
	"dist/**",
}

type config struct {
	ignorePatterns []string
	pairing        bool
	claudeInclude  bool
	brokenLinks    bool
}

type rawConfig struct {
	Files  rawFilesConfig  `json:"files"`
	Linter rawLinterConfig `json:"linter"`
}

type rawFilesConfig struct {
	Ignore []string `json:"ignore"`
}

type rawLinterConfig struct {
	Rules rawRulesConfig `json:"rules"`
}

type rawRulesConfig struct {
	Pairing       *bool `json:"pairing"`
	ClaudeInclude *bool `json:"claudeInclude"`
	BrokenLinks   *bool `json:"brokenLinks"`
}

func loadConfig(root string) (config, error) {
	cfg := config{
		ignorePatterns: append([]string(nil), defaultIgnorePatterns...),
		pairing:        true,
		claudeInclude:  true,
		brokenLinks:    true,
	}

	configPath := filepath.Join(root, configFileName)
	exists, err := fileExists(configPath)
	if err != nil {
		return config{}, err
	}
	if !exists {
		return cfg, nil
	}

	content, err := fsReadFile(configPath)
	if err != nil {
		return config{}, err
	}

	var raw rawConfig
	decoder := json.NewDecoder(strings.NewReader(string(content)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return config{}, fmt.Errorf("parse %s: %w", configPath, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return config{}, fmt.Errorf("parse %s: unexpected trailing content", configPath)
	}

	if raw.Files.Ignore != nil {
		cfg.ignorePatterns = append([]string(nil), raw.Files.Ignore...)
	}
	if raw.Linter.Rules.Pairing != nil {
		cfg.pairing = *raw.Linter.Rules.Pairing
	}
	if raw.Linter.Rules.ClaudeInclude != nil {
		cfg.claudeInclude = *raw.Linter.Rules.ClaudeInclude
	}
	if raw.Linter.Rules.BrokenLinks != nil {
		cfg.brokenLinks = *raw.Linter.Rules.BrokenLinks
	}

	return cfg, nil
}

func shouldSkipPath(root, currentPath string, ignorePatterns []string) bool {
	rel, err := fsRel(root, currentPath)
	if err != nil {
		return false
	}

	rel = filepath.ToSlash(rel)
	rel = strings.TrimPrefix(rel, "./")
	if rel == "." || rel == "" {
		return false
	}

	for _, pattern := range ignorePatterns {
		if matchesIgnorePattern(pattern, rel) {
			return true
		}
	}

	return false
}

func matchesIgnorePattern(pattern, rel string) bool {
	pattern = strings.TrimSpace(pattern)
	pattern = filepath.ToSlash(pattern)
	pattern = strings.TrimPrefix(pattern, "./")
	pattern = strings.TrimPrefix(pattern, "/")
	if pattern == "" {
		return false
	}

	if strings.HasSuffix(pattern, "/**") {
		prefix := strings.TrimSuffix(pattern, "/**")
		return rel == prefix || strings.HasPrefix(rel, prefix+"/")
	}

	matched, err := pathpkg.Match(pattern, rel)
	if err == nil && matched {
		return true
	}

	if strings.ContainsAny(pattern, "*?[") {
		return false
	}

	return rel == pattern || strings.HasPrefix(rel, pattern+"/")
}
