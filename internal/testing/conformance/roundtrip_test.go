package conformance

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// fixRoundTrips lists own fixtures held to a stricter fix check than
// TestOwnFixtures: their quick-fixes must produce `<name>.fixed.php` byte
// for byte, whitespace included, and leave nothing for the rule to report.
var fixRoundTrips = []struct {
	rule     string
	fixtures []string
}{
	{"RepeatedMembershipScan", []string{"risky"}},
	{"RepeatedSortInLoop", []string{"risky"}},
	{"QuadraticDuplicateSearch", []string{"risky"}},
	{"NestedLoopJoin", []string{"risky"}},
	{"HandWrittenQuadraticSort", []string{"basic"}},
	{"RepeatedPrefixSum", []string{"risky"}},
	{"RepeatedGroupingScan", []string{"risky"}},
	{"RepeatedArrayShiftDrain", []string{"basic"}},
	{"RepeatedCountingScan", []string{"risky"}},
	{"SortUsedForExtremum", []string{"risky"}},
	{"RepeatedArrayUnshift", []string{"basic"}},
	{"RepeatedDeduplicationScan", []string{"risky"}},
	{"RepeatedWindowSum", []string{"risky"}},
	{"RepeatedArraySearch", []string{"risky"}},
	{"RepeatedWindowExtremum", []string{"risky"}},
	{"RepeatedStringPrepend", []string{"basic"}},
	{"RepeatedMembershipFilter", []string{"risky", "exclude"}},
	{"RepeatedStringSliceDrain", []string{"basic"}},
	{"ByteReverseByPrepending", []string{"basic"}},
	{"RepeatedRangeSum", []string{"risky"}},
	{"RepeatedGroupedSum", []string{"risky"}},
	{"RepeatedByteSearch", []string{"basic"}},
	{"SortUsedForOrderCheck", []string{"basic"}},
	{"SortUsedForTopK", []string{"risky"}},
	{"RepeatedRankScan", []string{"risky"}},
	{"RepeatedRangeExtremum", []string{"risky"}},
	{"RepeatedGroupedExtremum", []string{"risky"}},
	{"RepeatedByteCount", []string{"basic"}},
	{"SortUsedForMultisetComparison", []string{"risky"}},
	{"SortUsedForDuplicateCheck", []string{"basic"}},
	{"SortUsedForMedian", []string{"risky"}},
	{"QuadraticTwoSumSearch", []string{"risky"}},
	{"QuadraticEqualPairCount", []string{"risky"}},
	{"RepeatedSetContainmentScan", []string{"basic"}},
	{"RepeatedWindowDistinctCount", []string{"basic"}},
	{"RepeatedGroupedDistinctCount", []string{"risky"}},
	{"RepeatedIntervalCount", []string{"risky"}},
	{"RepeatedIntervalSum", []string{"basic"}},
	{"RepeatedWindowMedian", []string{"risky"}},
	{"RepeatedRangeDistinctCount", []string{"risky"}},
	{"RepeatedFirstMatchScan", []string{"basic"}},
	{"QuadraticInversionCount", []string{"risky"}},
	{"NestedEqualPairCount", []string{"risky"}},
	{"RepeatedArrayKeyMembership", []string{"basic"}},
	{"ShrinkingCommonPrefixScan", []string{"risky"}},
	{"RepeatedSuffixSearch", []string{"risky"}},
	{"QuadraticModeSelection", []string{"risky"}},
	{"RepeatedValueFrequencyScan", []string{"risky"}},
	{"RepeatedIntervalExistenceScan", []string{"risky"}},
	{"LoopInvariantAggregate", []string{"basic"}},
	{"LoopInvariantArrayKeys", []string{"basic"}},
	{"LoopInvariantStringTransform", []string{"basic"}},
	{"RepeatedPrefixSetScan", []string{"basic"}},
	{"RepeatedSuffixSetScan", []string{"risky"}},
	{"RepeatedIntervalOverlapCount", []string{"risky"}},
	{"RepeatedSubstringSetScan", []string{"basic"}},
	{"RepeatedIntervalContainmentCount", []string{"risky"}},
	{"RepeatedRangeMedian", []string{"risky", "descending"}},
	{"QuadraticIncreasingSubsequence", []string{"basic", "max"}},
	{"RepeatedNearestValueScan", []string{"risky", "inline", "reverse-temporary", "reverse-inline"}},
	{"RepeatedRangeValueFrequency", []string{"risky", "materialized-first", "materialized-after"}},
	{"QuadraticMaximumSubarray", []string{"basic"}},
	{"RepeatedRangeRank", []string{"risky", "materialized-counter-first", "materialized-slice-first"}},
	{"RepeatedSubstringPalindrome", []string{"risky"}},
	{"QuadraticSubarraySumCount", []string{"basic"}},
	{"RepeatedRectangleSum", []string{"risky"}},
	{"RepeatedSubstringByteFrequency", []string{"risky", "materialized"}},
	{"QuadraticNextGreaterElement", []string{"basic"}},
	{"QuadraticLongestDistinctSubstring", []string{"basic"}},
	{"SortUsedForByteAnagramCheck", []string{"risky"}},
	{"RepeatedRangeKthSelection", []string{"risky", "descending"}},
	{"RepeatedPrefixSetCount", []string{"risky"}},
	{"QuadraticHistogramRectangle", []string{"basic", "min-assignment", "max-assignment", "min-max-assignments"}},
	{"QuadraticTrappedRainWater", []string{"basic"}},
	{"RepeatedSuffixSetCount", []string{"risky"}},
	{"QuadraticStockProfit", []string{"basic", "max-assignment"}},
	{"QuadraticSubarrayMinimumSum", []string{"basic", "min-assignment"}},
	{"RepeatedRangeBitwiseOr", []string{"risky", "materialized-mask-first", "materialized-slice-first"}},
	{"RepeatedRangeBitwiseXor", []string{"risky", "materialized-mask-first", "materialized-slice-first"}},
	{"QuadraticSubarrayMaximumSum", []string{"basic", "max-assignment"}},
	{"RepeatedArrayRotation", []string{"basic", "countdown"}},
	{"RepeatedRangeBitwiseAnd", []string{"risky", "materialized-mask-first", "materialized-slice-first"}},
	{"RepeatedRangeProduct", []string{"risky", "materialized-slice"}},
	{"QuadraticSubarrayRangeSum", []string{"basic", "min-assignment", "max-assignment", "both-assignments"}},
	{"RepeatedRangeSuccessorScan", []string{"risky", "materialized-best-first", "materialized-slice-first"}},
	{"QuadraticLongestZeroSumSubarray", []string{"basic", "nested-if"}},
	{"RepeatedSubstringAnagramQueries", []string{"risky", "materialized-slices"}},
	{"RepeatedRangePredecessorScan", []string{"risky", "materialized-best-first", "materialized-slice-first"}},
	{"QuadraticLongestTargetSumSubarray", []string{"basic", "nested-if"}},
	{"RepeatedWindowProduct", []string{"risky", "materialized-slice"}},
	{"RepeatedWindowBitwiseXor", []string{"risky"}},
	{"QuadraticSubarrayXorCount", []string{"basic"}},
	{"RepeatedRangeBoundedCount", []string{"risky"}},
	{"ContentLengthUsesCharacterCount", []string{"basic"}},
	{"Formatting", []string{"basic"}},
	{"JsonIntegerPrecisionLoss", []string{"basic"}},
	{"NanCheckedWithEquality", []string{"basic"}},
	{"OpenSslVerifyTruthyResult", []string{"basic", "conditions"}},
	{"PasswordComparedWithFreshHash", []string{"basic"}},
	{"PdoExecuteArrayReplacesBindings", []string{"basic"}},
	{"RepeatedCookieHeaderReplacement", []string{"basic"}},
	{"SortComparatorReturnsBoolean", []string{"basic"}},
	{"SortComparatorReturnsFloat", []string{"basic"}},
	{"UsortDiscardsRequiredKeys", []string{"basic"}},
	{"ValidatedIntegerZeroRejected", []string{"basic", "options"}},
}

// TestOwnFixturesRoundTrip applies the fixes of each listed fixture in one
// pass and analyzes the result again. Its name matches `make fixtures`.
func TestOwnFixturesRoundTrip(t *testing.T) {
	for _, c := range fixRoundTrips {
		if !wanted([]string{c.rule}) {
			continue
		}
		dir := filepath.Join(ownRoot, strings.ToLower(c.rule), "testdata")
		for _, name := range c.fixtures {
			t.Run(c.rule+"/"+name, func(t *testing.T) {
				req, marked, fixed := ownCase(t, c.rule, dir, filepath.Join(dir, name+".php"), ".json")
				if fixed == nil {
					t.Fatalf("%s.fixed.php is missing", name)
				}
				clean, _, err := ParseMarkup(marked)
				if err != nil {
					t.Fatal(err)
				}
				req.Source = clean
				out, err := engine.Fix(req)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(out, fixed) {
					t.Fatalf("fixed output differs:\n--- want\n%s\n--- got\n%s", fixed, out)
				}
				req.Source = out
				again, err := engine.Analyze(req)
				if err != nil {
					t.Fatal(err)
				}
				if len(again) != 0 {
					t.Fatalf("the fixes left findings: %+v", again)
				}
			})
		}
	}
}
