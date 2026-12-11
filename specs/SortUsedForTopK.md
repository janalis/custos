---
id: SortUsedForTopK
group: Complexity
kind: semantic
needs: [names]
php: { min: "", max: "" }
---

# SortUsedForTopK

## Summary

Retain only the requested sorted prefix instead of sorting every input value. A bounded heap can replace O(n log n) full sorting with O(n log(k+1)) time and O(k) heap storage when the input contains more than k values.

## Detection

The complete function has one ordinary array parameter without a reference, default or variadic binding, and does not return by reference. Its only statements call the global sort or rsort on that parameter with default flags, then return the global array_slice of that same parameter at decimal integer offset zero with a positive decimal integer literal length.

The requested length has no leading zero, separators or sign and is at most the signed 64-bit integer maximum. Calls use exact positional arguments, without names, references or unpacking. The parameter is neither a superglobal nor the reserved this variable.

## Exceptions (no report)

Other function bodies, retained sorted inputs, different offsets, nonpositive or computed lengths, other sort modes, unresolved or shadowed builtins and reference parameters are excluded. A complexity estimate alone does not establish an optimization opportunity.

## Report

- Range: the sort or rsort call.
- Severity: warning.
- Message: `Retain only the requested sorted prefix: O(n log n) full sorting can become O(n log(k+1)) time with O(k) heap storage.`

Here n is input cardinality and k is the requested positive count. Integer comparisons have constant modeled cost.

## Fix

From PHP 8.0, offer an explicitly risky whole-function rewrite when there are no comments or ticks. Use the original body when the input contains at most k values, or when any element is not an integer or is a referenced cell. Validate references with the builtin reflection facility. Release generated temporaries before entering the original body, preserving unsupported comparisons, warnings, errors, reference behavior and object destruction order.

For a larger reference-free integer input, maintain a local heap of at most k values. For ascending output, use a maximum heap retaining the smallest k values; for descending output, use a minimum heap retaining the largest k values. Retain duplicate values with their correct multiplicities. Finally sort the heap in the original direction and return its numeric value list, ignoring input keys exactly as the original sort and slice do.

Calculate heap parents and child bounds with integer division and only calculate doubled child indexes after proving the node has children. Bound all heap indexes by the actual input size, without allocating a requested-size array in advance. This preserves extreme requested counts without overflowing index arithmetic or allocating unnecessarily. Generated local names do not collide with the original function. Additional storage and changed evaluation timing require risky-fix opt-in.

## Options

None.

## PHP versions

Diagnostics have no gating. The quick-fix requires PHP 8.0 or newer.

## Examples

```php
<?php

function smallest_three(array $values)
{
    <warning descr="Retain only the requested sorted prefix: O(n log n) full sorting can become O(n log(k+1)) time with O(k) heap storage.">sort($values)</warning>;

    return array_slice($values, 0, 3);
}
```

```php
<?php

function smallest_three(array $values)
{
    $__custosTopKCount = \count($values);
    if ($__custosTopKCount <= 3) {
        unset(
            $__custosTopKCount,
            $__custosTopKValue,
            $__custosTopKKey,
            $__custosTopKHeap,
            $__custosTopKSize,
            $__custosTopKHole,
            $__custosTopKParent,
            $__custosTopKTemp,
            $__custosTopKChild
        );
        sort($values);

        return array_slice($values, 0, 3);
    }
    foreach ($values as $__custosTopKKey => $__custosTopKValue) {
        if (
            !\is_int($__custosTopKValue)
            || \ReflectionReference::fromArrayElement($values, $__custosTopKKey) !== null
        ) {
            unset(
                $__custosTopKCount,
                $__custosTopKValue,
                $__custosTopKKey,
                $__custosTopKHeap,
                $__custosTopKSize,
                $__custosTopKHole,
                $__custosTopKParent,
                $__custosTopKTemp,
                $__custosTopKChild
            );
            sort($values);

            return array_slice($values, 0, 3);
        }
    }
    $__custosTopKHeap = array();
    $__custosTopKSize = 0;
    foreach ($values as $__custosTopKValue) {
        if ($__custosTopKSize < 3) {
            $__custosTopKHole = $__custosTopKSize;
            $__custosTopKHeap[] = $__custosTopKValue;
            $__custosTopKSize++;
            while ($__custosTopKHole > 0) {
                $__custosTopKParent = \intdiv($__custosTopKHole - 1, 2);
                if ($__custosTopKHeap[$__custosTopKHole] > $__custosTopKHeap[$__custosTopKParent]) {
                    $__custosTopKTemp = $__custosTopKHeap[$__custosTopKHole];
                    $__custosTopKHeap[$__custosTopKHole] = $__custosTopKHeap[$__custosTopKParent];
                    $__custosTopKHeap[$__custosTopKParent] = $__custosTopKTemp;
                    $__custosTopKHole = $__custosTopKParent;
                } else {
                    break;
                }
            }
        } elseif ($__custosTopKValue < $__custosTopKHeap[0]) {
            $__custosTopKHeap[0] = $__custosTopKValue;
            $__custosTopKHole = 0;
            while ($__custosTopKHole < \intdiv($__custosTopKSize, 2)) {
                $__custosTopKChild = $__custosTopKHole * 2 + 1;
                if (
                    $__custosTopKChild + 1 < $__custosTopKSize
                    && $__custosTopKHeap[$__custosTopKChild + 1] > $__custosTopKHeap[$__custosTopKChild]
                ) {
                    $__custosTopKChild++;
                }
                if ($__custosTopKHeap[$__custosTopKHole] >= $__custosTopKHeap[$__custosTopKChild]) {
                    break;
                }
                $__custosTopKTemp = $__custosTopKHeap[$__custosTopKHole];
                $__custosTopKHeap[$__custosTopKHole] = $__custosTopKHeap[$__custosTopKChild];
                $__custosTopKHeap[$__custosTopKChild] = $__custosTopKTemp;
                $__custosTopKHole = $__custosTopKChild;
            }
        }
    }
    \sort($__custosTopKHeap);

    return $__custosTopKHeap;
}
```

## Divergences

Native custos inspection, independently specified; no EA counterpart or EA conformance requirement.
