package harnesslint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	execPlanFileRE    = regexp.MustCompile(`^(\d+)-.+\.md$`)
	openCheckboxRE    = regexp.MustCompile(`(?m)^\s*-\s\[\s\]`)
	anyCheckboxRE     = regexp.MustCompile(`(?m)^\s*-\s\[(?: |x|X)\]`)
	execPlanHeadingRE = regexp.MustCompile(`(?m)^#\s+Exec Plan\s+(\d+):\s+(.+?)\s*$`)
)

type execPlanRecord struct {
	id              string
	path            string
	title           string
	hasOpenCheckbox bool
	hasCheckbox     bool
}

func lintExecutionPlans(root string, ignorePatterns []string) ([]Issue, error) {
	activePlans, err := loadExecPlans(root, filepath.Join("docs", "exec-plans", "active"), ignorePatterns)
	if err != nil {
		return nil, err
	}

	completedPlans, err := loadExecPlans(root, filepath.Join("docs", "exec-plans", "completed"), ignorePatterns)
	if err != nil {
		return nil, err
	}

	var issues []Issue
	issues = append(issues, lintDuplicateExecPlanIDs(append(append([]execPlanRecord(nil), activePlans...), completedPlans...))...)

	for _, plan := range activePlans {
		issues = append(issues, Issue{
			Path:    plan.path,
			Rule:    "exec-plan-active-present",
			Message: fmt.Sprintf("active execution plan %s is present during lint; close its checkboxes and move it to docs/exec-plans/completed/ before the final lint run", planLabel(plan)),
		})

		if plan.hasCheckbox && !plan.hasOpenCheckbox {
			issues = append(issues, Issue{
				Path:    plan.path,
				Rule:    "exec-plan-active-fully-complete",
				Message: fmt.Sprintf("execution plan %s has no open checkboxes but still lives in docs/exec-plans/active/; move it to docs/exec-plans/completed/", planLabel(plan)),
			})
		}
	}

	for _, plan := range completedPlans {
		if !plan.hasOpenCheckbox {
			continue
		}

		issues = append(issues, Issue{
			Path:    plan.path,
			Rule:    "exec-plan-completed-open-checkbox",
			Message: fmt.Sprintf("completed execution plan %s still has open checkboxes; close them or move the plan back to docs/exec-plans/active/", planLabel(plan)),
		})
	}

	return issues, nil
}

func loadExecPlans(root, relDir string, ignorePatterns []string) ([]execPlanRecord, error) {
	dir := filepath.Join(root, relDir)
	entries, err := fsReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var plans []execPlanRecord
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		if shouldSkipPath(root, path, ignorePatterns) {
			continue
		}

		matches := execPlanFileRE.FindStringSubmatch(entry.Name())
		if len(matches) != 2 {
			continue
		}

		content, err := fsReadFile(path)
		if err != nil {
			return nil, err
		}

		title := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		if headingMatches := execPlanHeadingRE.FindStringSubmatch(string(content)); len(headingMatches) == 3 {
			title = headingMatches[2]
		}

		plans = append(plans, execPlanRecord{
			id:              matches[1],
			path:            path,
			title:           title,
			hasOpenCheckbox: openCheckboxRE.Match(content),
			hasCheckbox:     anyCheckboxRE.Match(content),
		})
	}

	sort.Slice(plans, func(i, j int) bool { return lessExecPlan(plans[i], plans[j]) })

	return plans, nil
}

func lintDuplicateExecPlanIDs(plans []execPlanRecord) []Issue {
	grouped := make(map[string][]execPlanRecord)
	for _, plan := range plans {
		grouped[plan.id] = append(grouped[plan.id], plan)
	}

	var ids []string
	for id, group := range grouped {
		if len(group) > 1 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)

	var issues []Issue
	for _, id := range ids {
		group := grouped[id]
		var paths []string
		for _, plan := range group {
			paths = append(paths, filepath.ToSlash(plan.path))
		}
		sort.Strings(paths)

		for _, plan := range group {
			issues = append(issues, Issue{
				Path:    plan.path,
				Rule:    "exec-plan-duplicate-id",
				Message: fmt.Sprintf("execution plan ID %s is duplicated across: %s", id, strings.Join(paths, ", ")),
			})
		}
	}

	return issues
}

func planLabel(plan execPlanRecord) string {
	if strings.TrimSpace(plan.title) == "" {
		return plan.id
	}

	return fmt.Sprintf("%s (%s)", plan.id, strings.TrimSpace(plan.title))
}

func lessExecPlan(a, b execPlanRecord) bool {
	if a.id != b.id {
		return a.id < b.id
	}
	return a.path < b.path
}
