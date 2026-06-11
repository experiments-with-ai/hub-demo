package main

import (
	"fmt"
	"os"

	"github.com/Andrew-Sem/hub/packages/harness-linter/internal/harnesslint"
)

func main() {
	root := "."
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "usage: harnessfix [root]")
		os.Exit(1)
	}
	if len(os.Args) == 2 {
		root = os.Args[1]
	}

	result, err := harnesslint.Fix(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	for _, fix := range result.Applied {
		fmt.Fprintf(os.Stderr, "%s: [%s] %s\n", fix.Path, fix.Rule, fix.Message)
	}

	for _, issue := range result.Remaining {
		fmt.Fprintf(os.Stderr, "%s: [%s] %s\n", issue.Path, issue.Rule, issue.Message)
	}

	if len(result.Remaining) > 0 {
		os.Exit(1)
	}
}
