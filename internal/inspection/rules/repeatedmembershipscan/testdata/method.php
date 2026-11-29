<?php
class PackageSelector {
    protected function select(array $packages, array $excludedNames) {
        $result = [];
        foreach ($packages as $package) {
            if (<warning descr="Index the unchanged membership array: O(n*m) scanning can become expected O(n+m) with O(m) extra space; preserve strict value types.">in_array($package->getName(), $excludedNames, true)</warning>) {
                continue;
            }
            $result[] = $package;
        }
        return $result;
    }
}
