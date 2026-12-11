---
id: QuadraticTwoSumSearch
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# QuadraticTwoSumSearch

## Summary

Look up integer complements instead of testing every pair of positions. A hash set can replace O(n²) pair searching with expected O(n) time and O(n) auxiliary space.

## Detection

The complete function has an ordinary array parameter followed by an integer target parameter, with no references, defaults or variadics. Its only statements store the input's global count in a local bound, run the nested loops and return false. The function does not return by reference.

The outer loop starts its index at decimal integer zero, increments it by one and continues while it is less than the saved bound. The inner loop starts its separate index at outer-index plus decimal integer one, increments it by one and uses the same strict bound. Its only statement returns true when the sum of the input values at the outer and inner indexes, in that order, is strictly identical to the target. The sum and the target may stand on either side of that identity test. No else or elseif branches are allowed.

Input, target, bound and both indexes are distinct ordinary variable cells, not superglobals or the reserved this variable. Array offsets use square brackets. The count call has exactly one positional input argument, with no names, references or unpacking.

## Exceptions (no report)

Other bodies, changed loop boundaries, shared index roles, different arithmetic, loose comparisons, additional effects, unresolved count calls and reference parameters are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the entire outer counted loop.
- Severity: warning.
- Message: `Look up integer complements: O(n²) pair searching can become expected O(n) time with O(n) auxiliary space.`

Here n is the input cardinality. Hash lookups assume expected constant-time access, and integer arithmetic has constant modeled cost.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. Validate the complete input before searching: keys must form the insertion-ordered integer list zero through n-1, every value must be an integer and no element may be referenced. Check references with the builtin reflection facility.

For each value, establish that target minus value fits the integer range without first performing that subtraction. For positive values, compare the target with the integer minimum plus that value; for negative values, compare with the integer maximum plus that value. An unsupported input or potentially overflowing complement runs the original body after releasing generated temporaries. This retains original coercions, addition overflow behavior, errors, warnings and early matches, including when an unsupported value appears after a matching pair.

Only after all validation succeeds, traverse the input again. Compute each complement, test whether an earlier value has that complement, then insert the current value. Looking up before inserting preserves the requirement for distinct positions and correctly handles duplicate values. Return the original boolean result. Generated locals do not collide with the original function. Additional memory and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function has_pair(array $values, int $target)
{
    $n = count($values);
    <warning descr="Look up integer complements: O(n²) pair searching can become expected O(n) time with O(n) auxiliary space.">for ($i = 0; $i < $n; ++$i) {
        for ($j = $i + 1; $j < $n; ++$j) {
            if ($values[$i] + $values[$j] === $target) {
                return true;
            }
        }
    }</warning>

    return false;
}
```

```php
<?php

function has_pair(array $values, int $target)
{
    $__custosTwoSumPosition = 0;
    foreach ($values as $__custosTwoSumKey => $__custosTwoSumValue) {
        if (
            $__custosTwoSumKey !== $__custosTwoSumPosition
            || !\is_int($__custosTwoSumValue)
            || \ReflectionReference::fromArrayElement($values, $__custosTwoSumKey) !== null
        ) {
            unset(
                $__custosTwoSumPosition,
                $__custosTwoSumKey,
                $__custosTwoSumValue,
                $__custosTwoSumSeen,
                $__custosTwoSumComplement
            );
            $n = count($values);
            for ($i = 0; $i < $n; ++$i) {
                for ($j = $i + 1; $j < $n; ++$j) {
                    if ($values[$i] + $values[$j] === $target) {
                        return true;
                    }
                }
            }

            return false;
        }
        if (
            ($__custosTwoSumValue > 0 && $target < \PHP_INT_MIN + $__custosTwoSumValue)
            || ($__custosTwoSumValue < 0 && $target > \PHP_INT_MAX + $__custosTwoSumValue)
        ) {
            unset(
                $__custosTwoSumPosition,
                $__custosTwoSumKey,
                $__custosTwoSumValue,
                $__custosTwoSumSeen,
                $__custosTwoSumComplement
            );
            $n = count($values);
            for ($i = 0; $i < $n; ++$i) {
                for ($j = $i + 1; $j < $n; ++$j) {
                    if ($values[$i] + $values[$j] === $target) {
                        return true;
                    }
                }
            }

            return false;
        }
        $__custosTwoSumPosition++;
    }
    $__custosTwoSumSeen = array();
    foreach ($values as $__custosTwoSumValue) {
        $__custosTwoSumComplement = $target - $__custosTwoSumValue;
        if (isset($__custosTwoSumSeen[$__custosTwoSumComplement])) {
            return true;
        }
        $__custosTwoSumSeen[$__custosTwoSumValue] = true;
    }

    return false;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
