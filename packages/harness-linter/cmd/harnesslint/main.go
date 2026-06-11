package main

import (
	"fmt"
	"os"

	"github.com/Andrew-Sem/hub/packages/harness-linter/internal/harnesslint"
)

func main() {
	root := "."
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: harnesslint [root]")
		os.Exit(1)
	}
	if len(os.Args) == 2 {
		root = os.Args[1]
	}

	issues, err := harnesslint.Lint(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, issue := range issues {
		fmt.Fprintf(os.Stderr, "%s: [%s] %s\n", issue.Path, issue.Rule, issue.Message)
	}

	if len(issues) > 0 {
		os.Exit(1)
	}
}
