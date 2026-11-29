<?php
function range_masks(array $values,array $queries){
$__custosRangeOrCount=\count($values);
if ($__custosRangeOrCount<2 || $__custosRangeOrCount>\intdiv(\PHP_INT_MAX,2) || \count($queries)<$__custosRangeOrCount) {unset($__custosRangeOrCount,$__custosRangeOrKey,$__custosRangeOrValue,$__custosRangeOrQuery,$__custosRangeOrValues,$__custosRangeOrLogs,$__custosRangeOrPowers,$__custosRangeOrTable,$__custosRangeOrPosition,$__custosRangeOrHalf,$__custosRangeOrWidth,$__custosRangeOrLevel,$__custosRangeOrLimit,$__custosRangeOrCells,$__custosRangeOrRow,$__custosRangeOrOffset,$__custosRangeOrLength,$__custosRangeOrResult);$out=[];foreach($queries as $query){$slice=array_slice($values,$query[0],$query[1]);$mask=0;foreach($slice as$value){$mask|=$value;}$out[]=$mask;}return $out;}
foreach ($values as $__custosRangeOrKey=>$__custosRangeOrValue) {if (!\is_int($__custosRangeOrValue) || $__custosRangeOrValue<0 || \ReflectionReference::fromArrayElement($values,$__custosRangeOrKey)!==null) {unset($__custosRangeOrCount,$__custosRangeOrKey,$__custosRangeOrValue,$__custosRangeOrQuery,$__custosRangeOrValues,$__custosRangeOrLogs,$__custosRangeOrPowers,$__custosRangeOrTable,$__custosRangeOrPosition,$__custosRangeOrHalf,$__custosRangeOrWidth,$__custosRangeOrLevel,$__custosRangeOrLimit,$__custosRangeOrCells,$__custosRangeOrRow,$__custosRangeOrOffset,$__custosRangeOrLength,$__custosRangeOrResult);$out=[];foreach($queries as $query){$slice=array_slice($values,$query[0],$query[1]);$mask=0;foreach($slice as$value){$mask|=$value;}$out[]=$mask;}return $out;}}
foreach ($queries as $__custosRangeOrKey=>$__custosRangeOrQuery) {
if (!\is_array($__custosRangeOrQuery) || \count($__custosRangeOrQuery)!==2 || !\array_key_exists(0,$__custosRangeOrQuery) || !\array_key_exists(1,$__custosRangeOrQuery) || !\is_int($__custosRangeOrQuery[0]) || !\is_int($__custosRangeOrQuery[1]) || $__custosRangeOrQuery[0]<0 || $__custosRangeOrQuery[1]<0 || \ReflectionReference::fromArrayElement($queries,$__custosRangeOrKey)!==null || \ReflectionReference::fromArrayElement($__custosRangeOrQuery,0)!==null || \ReflectionReference::fromArrayElement($__custosRangeOrQuery,1)!==null) {unset($__custosRangeOrCount,$__custosRangeOrKey,$__custosRangeOrValue,$__custosRangeOrQuery,$__custosRangeOrValues,$__custosRangeOrLogs,$__custosRangeOrPowers,$__custosRangeOrTable,$__custosRangeOrPosition,$__custosRangeOrHalf,$__custosRangeOrWidth,$__custosRangeOrLevel,$__custosRangeOrLimit,$__custosRangeOrCells,$__custosRangeOrRow,$__custosRangeOrOffset,$__custosRangeOrLength,$__custosRangeOrResult);$out=[];foreach($queries as $query){$slice=array_slice($values,$query[0],$query[1]);$mask=0;foreach($slice as$value){$mask|=$value;}$out[]=$mask;}return $out;}
}
$__custosRangeOrValues=\array_values($values);$__custosRangeOrTable=array($__custosRangeOrValues);$__custosRangeOrPowers=array(1);$__custosRangeOrLogs=array(0,0);
for($__custosRangeOrPosition=2;$__custosRangeOrPosition<=$__custosRangeOrCount;$__custosRangeOrPosition++){$__custosRangeOrLogs[$__custosRangeOrPosition]=$__custosRangeOrLogs[\intdiv($__custosRangeOrPosition,2)]+1;}
$__custosRangeOrHalf=1;$__custosRangeOrLevel=1;$__custosRangeOrCells=$__custosRangeOrCount;
while($__custosRangeOrHalf<=\intdiv($__custosRangeOrCount,2)){
$__custosRangeOrWidth=$__custosRangeOrHalf*2;$__custosRangeOrLimit=$__custosRangeOrCount-$__custosRangeOrWidth+1;
if($__custosRangeOrCells>\PHP_INT_MAX-$__custosRangeOrLimit){unset($__custosRangeOrCount,$__custosRangeOrKey,$__custosRangeOrValue,$__custosRangeOrQuery,$__custosRangeOrValues,$__custosRangeOrLogs,$__custosRangeOrPowers,$__custosRangeOrTable,$__custosRangeOrPosition,$__custosRangeOrHalf,$__custosRangeOrWidth,$__custosRangeOrLevel,$__custosRangeOrLimit,$__custosRangeOrCells,$__custosRangeOrRow,$__custosRangeOrOffset,$__custosRangeOrLength,$__custosRangeOrResult);$out=[];foreach($queries as $query){$slice=array_slice($values,$query[0],$query[1]);$mask=0;foreach($slice as$value){$mask|=$value;}$out[]=$mask;}return $out;}
$__custosRangeOrCells+=$__custosRangeOrLimit;$__custosRangeOrRow=array();
for($__custosRangeOrPosition=0;$__custosRangeOrPosition<$__custosRangeOrLimit;$__custosRangeOrPosition++){$__custosRangeOrRow[$__custosRangeOrPosition]=$__custosRangeOrTable[$__custosRangeOrLevel-1][$__custosRangeOrPosition]|$__custosRangeOrTable[$__custosRangeOrLevel-1][$__custosRangeOrPosition+$__custosRangeOrHalf];}
$__custosRangeOrTable[$__custosRangeOrLevel]=$__custosRangeOrRow;$__custosRangeOrPowers[$__custosRangeOrLevel]=$__custosRangeOrWidth;$__custosRangeOrLevel++;$__custosRangeOrHalf=$__custosRangeOrWidth;
}
$__custosRangeOrResult=array();
foreach($queries as $__custosRangeOrQuery){
$__custosRangeOrOffset=$__custosRangeOrQuery[0];$__custosRangeOrLength=$__custosRangeOrQuery[1];
if($__custosRangeOrOffset>=$__custosRangeOrCount || $__custosRangeOrLength===0){$__custosRangeOrResult[]=0;continue;}
if($__custosRangeOrLength>$__custosRangeOrCount-$__custosRangeOrOffset){$__custosRangeOrLength=$__custosRangeOrCount-$__custosRangeOrOffset;}
$__custosRangeOrLevel=$__custosRangeOrLogs[$__custosRangeOrLength];$__custosRangeOrWidth=$__custosRangeOrPowers[$__custosRangeOrLevel];
$__custosRangeOrResult[]=$__custosRangeOrTable[$__custosRangeOrLevel][$__custosRangeOrOffset]|$__custosRangeOrTable[$__custosRangeOrLevel][$__custosRangeOrOffset+$__custosRangeOrLength-$__custosRangeOrWidth];
}
return $__custosRangeOrResult;
}
