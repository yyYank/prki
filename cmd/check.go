package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	checkThreshold int
	checkStrategy  string
	checkBranch    string
)

type checkResult struct {
	group  FileGroup
	pass   bool
	reason string
}

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Check if child PRs meet size and complexity guidelines",
	Long: `Verify that each file group (child PR) is within acceptable size
and complexity thresholds.

Examples:
  prki check
  prki check --threshold 300
  prki check --strategy directory`,
	RunE: runCheck,
}

func runCheck(cmd *cobra.Command, args []string) error {
	files, err := getChangedFiles(checkBranch)
	if err != nil {
		return fmt.Errorf("failed to get changed files: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("No changed files found.")
		return nil
	}

	calculateComplexity(files)
	groups := groupFiles(files, checkStrategy)
	results := checkGroups(groups, checkThreshold)

	allPass := true
	for _, r := range results {
		if r.pass {
			fmt.Printf("  ✓ %s (%d lines) — pass\n", r.group.Name, r.group.TotalLines())
		} else {
			fmt.Printf("  ✗ %s (%d lines) — fail: %s\n", r.group.Name, r.group.TotalLines(), r.reason)
			allPass = false
		}
	}

	if allPass {
		fmt.Println("\nAll groups pass.")
	} else {
		fmt.Println("\nSome groups need attention.")
	}
	return nil
}

func checkGroup(g FileGroup, threshold int) checkResult {
	if g.TotalLines() > threshold {
		return checkResult{
			group:  g,
			pass:   false,
			reason: fmt.Sprintf("size %d lines exceeds threshold %d", g.TotalLines(), threshold),
		}
	}
	if g.RiskLevel() == "高" {
		return checkResult{
			group:  g,
			pass:   false,
			reason: "complexity is high",
		}
	}
	return checkResult{
		group: g,
		pass:  true,
	}
}

func checkGroups(groups []FileGroup, threshold int) []checkResult {
	results := make([]checkResult, len(groups))
	for i, g := range groups {
		results[i] = checkGroup(g, threshold)
	}
	return results
}

func init() {
	checkCmd.Flags().IntVar(&checkThreshold, "threshold", 500, "Line count threshold per group")
	checkCmd.Flags().StringVar(&checkStrategy, "strategy", "semantic", "Grouping strategy (semantic|directory|filetype)")
	checkCmd.Flags().StringVar(&checkBranch, "branch", "", "Branch to check (default: current branch vs main)")

	rootCmd.AddCommand(checkCmd)
}
