package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janalis/custos/internal/inspection/analysis"
	"github.com/janalis/custos/internal/php/syntax"
	"github.com/janalis/custos/internal/project"
)

func TestComplexityEstimatesDoNotFailAnalysis(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.php")
	if err := os.WriteFile(path, []byte("<?php function walk(array $items) { foreach ($items as $item) { echo $item; } }"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"text", "json", "sarif", "checkstyle", "github"} {
		code, out, stderr := runCLI(t, "analyse", "--complexity", "--fail-on", "info", "--no-cache", "--format", format, path)
		if code != 0 {
			t.Fatalf("%s: %d %s", format, code, stderr)
		}
		if !strings.Contains(out, "walk") {
			t.Fatalf("%s lacks callable: %s", format, out)
		}
		if format == "json" {
			var result struct {
				Findings []map[string]any
			}
			if err := json.Unmarshal([]byte(out), &result); err != nil {
				t.Fatal(err)
			}
			if len(result.Findings) != 1 || result.Findings[0]["rule"] != "ComplexityEstimate" {
				t.Fatalf("report: %s", out)
			}
		}
	}
}

func TestComplexityRuleSelection(t *testing.T) {
	disabled := false
	rules := []analysis.Rule{complexitySelectionRule("RepeatedMembershipScan"), complexitySelectionRule("GrowingArrayMerge"), complexitySelectionRule("Other")}
	selected := project.ComplexityRules(rules, map[string]analysis.RuleConfig{"GrowingArrayMerge": {Enabled: &disabled}})
	if len(selected) != 1 || selected[0].ID() != "RepeatedMembershipScan" {
		t.Fatalf("selected: %v", selected)
	}
}

type complexitySelectionRule string

func (r complexitySelectionRule) ID() string                         { return string(r) }
func (complexitySelectionRule) Kinds() []syntax.NodeKind             { return nil }
func (complexitySelectionRule) Check(*analysis.Context, syntax.Node) {}

func TestAdditionalComplexityRuleSelection(t *testing.T) {
	for _, id := range []string{"HandWrittenQuadraticSort", "RepeatedPrefixSum", "RepeatedGroupingScan", "RepeatedArrayShiftDrain", "RepeatedCountingScan", "SortUsedForExtremum", "RepeatedDeduplicationScan", "RepeatedArrayUnshift", "RepeatedWindowSum", "RepeatedArraySearch", "RepeatedWindowExtremum", "RepeatedStringPrepend", "RepeatedMembershipFilter", "RepeatedStringSliceDrain", "ByteReverseByPrepending", "RepeatedRangeSum", "RepeatedGroupedSum", "RepeatedByteSearch", "SortUsedForOrderCheck", "SortUsedForTopK", "RepeatedRankScan", "RepeatedRangeExtremum", "RepeatedGroupedExtremum", "RepeatedByteCount", "SortUsedForMultisetComparison", "SortUsedForDuplicateCheck", "SortUsedForMedian", "QuadraticTwoSumSearch", "RepeatedSetContainmentScan", "QuadraticEqualPairCount", "RepeatedWindowDistinctCount", "RepeatedGroupedDistinctCount", "RepeatedIntervalCount", "RepeatedIntervalSum", "RepeatedWindowMedian", "RepeatedRangeDistinctCount", "RepeatedFirstMatchScan", "QuadraticInversionCount", "NestedEqualPairCount", "RepeatedArrayKeyMembership", "ShrinkingCommonPrefixScan", "RepeatedSuffixSearch", "QuadraticModeSelection", "RepeatedValueFrequencyScan", "RepeatedIntervalExistenceScan", "LoopInvariantAggregate", "LoopInvariantArrayKeys", "LoopInvariantStringTransform", "RepeatedPrefixSetScan", "RepeatedSuffixSetScan", "RepeatedIntervalOverlapCount", "RepeatedSubstringSetScan", "RepeatedIntervalContainmentCount", "RepeatedRangeMedian", "QuadraticIncreasingSubsequence", "RepeatedNearestValueScan", "RepeatedRangeValueFrequency", "QuadraticMaximumSubarray", "RepeatedRangeRank", "RepeatedSubstringPalindrome", "QuadraticSubarraySumCount", "RepeatedRectangleSum", "RepeatedSubstringByteFrequency", "QuadraticNextGreaterElement", "QuadraticLongestDistinctSubstring", "SortUsedForByteAnagramCheck", "RepeatedRangeKthSelection", "RepeatedPrefixSetCount", "QuadraticHistogramRectangle", "QuadraticTrappedRainWater", "RepeatedSuffixSetCount", "QuadraticStockProfit", "QuadraticSubarrayMinimumSum", "RepeatedRangeBitwiseOr", "RepeatedRangeBitwiseXor", "QuadraticSubarrayMaximumSum", "RepeatedArrayRotation", "RepeatedRangeBitwiseAnd", "RepeatedRangeProduct", "QuadraticSubarrayRangeSum", "RepeatedRangeSuccessorScan", "QuadraticLongestZeroSumSubarray", "RepeatedSubstringAnagramQueries", "RepeatedRangePredecessorScan", "QuadraticLongestTargetSumSubarray", "RepeatedWindowProduct", "RepeatedWindowBitwiseXor", "QuadraticSubarrayXorCount", "RepeatedRangeBoundedCount", "UnboundedSuffixProcessing", "RepeatedCursorHelperScan", "RepeatedUnicodePrefixScan", "GrowingStateSerialization", "RegexRestartBacktracking", "GeneratedRegexWildcardOverlap", "GrowingCollectionSort", "GrowingStringRescan", "GrowingCollectionProjection"} {
		selected := project.ComplexityRules([]analysis.Rule{complexitySelectionRule(id)}, nil)
		if len(selected) != 1 {
			t.Fatalf("missing complexity rule %s", id)
		}
		disabled := false
		if got := project.ComplexityRules(selected, map[string]analysis.RuleConfig{id: {Enabled: &disabled}}); len(got) != 0 {
			t.Fatalf("disabled rule selected: %s", id)
		}
	}
}

// An incomplete scope is reported by the rules and the estimates alike:
// each file lists it once.
func TestComplexityScopeIssueListedOncePerFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.php")
	if err := os.WriteFile(path, []byte("<?php function walk(array $items) { foreach ($items as $item) { echo $item; } }"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.php"), []byte("<?php function"), 0o600); err != nil {
		t.Fatal(err)
	}
	// All complexity rules report the gap with the estimates; a rule without
	// scan facts leaves it to the estimates alone.
	for _, args := range [][]string{nil, {"--rule", "RepeatedMembershipScan"}} {
		_, out, _ := runCLI(t, append(append([]string{"analyse", "--complexity", "--no-cache", "--format", "json"}, args...), path)...)
		var result struct {
			Analysis struct {
				Incomplete []struct{ Path, Reason string }
			}
		}
		if err := json.Unmarshal([]byte(out), &result); err != nil {
			t.Fatal(err, out)
		}
		seen := map[[2]string]int{}
		for _, issue := range result.Analysis.Incomplete {
			seen[[2]string{issue.Path, issue.Reason}]++
		}
		if seen[[2]string{path, "complexity-scope"}] != 1 {
			t.Fatalf("%v: %v %s", args, seen, out)
		}
	}
}
