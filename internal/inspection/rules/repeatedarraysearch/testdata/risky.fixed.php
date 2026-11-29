<?php function positions(array $needles,array $haystack) {
foreach ($needles as $__custosArraySearchKey => $__custosArraySearchValue) {
if ((!\is_int($__custosArraySearchValue) && !\is_string($__custosArraySearchValue)) || \ReflectionReference::fromArrayElement($needles, $__custosArraySearchKey) !== null) {unset($__custosArraySearchIndex,$__custosArraySearchResult,$__custosArraySearchKey,$__custosArraySearchValue,$__custosArraySearchHash); $result=[]; foreach($needles as $needle) { $result[]=array_search($needle,$haystack,true); } return $result; }
}
$__custosArraySearchIndex = array();
foreach ($haystack as $__custosArraySearchKey => $__custosArraySearchValue) {
if ((!\is_int($__custosArraySearchValue) && !\is_string($__custosArraySearchValue)) || \ReflectionReference::fromArrayElement($haystack, $__custosArraySearchKey) !== null) {unset($__custosArraySearchIndex,$__custosArraySearchResult,$__custosArraySearchKey,$__custosArraySearchValue,$__custosArraySearchHash); $result=[]; foreach($needles as $needle) { $result[]=array_search($needle,$haystack,true); } return $result; }
$__custosArraySearchHash = (\is_int($__custosArraySearchValue) ? 'i:' : 's:') . $__custosArraySearchValue;
if (!isset($__custosArraySearchIndex[$__custosArraySearchHash])) {$__custosArraySearchIndex[$__custosArraySearchHash] = $__custosArraySearchKey;}
}
$__custosArraySearchResult = array();
foreach ($needles as $__custosArraySearchValue) {
$__custosArraySearchHash = (\is_int($__custosArraySearchValue) ? 'i:' : 's:') . $__custosArraySearchValue;
$__custosArraySearchResult[] = isset($__custosArraySearchIndex[$__custosArraySearchHash]) ? $__custosArraySearchIndex[$__custosArraySearchHash] : false;
}
return $__custosArraySearchResult;
}
