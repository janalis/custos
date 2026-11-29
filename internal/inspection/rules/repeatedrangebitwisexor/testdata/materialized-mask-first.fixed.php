<?php
function range_xors(array $values,array $queries){
$__custosRangeXorCount=\count($values);
if ($__custosRangeXorCount<2 || $__custosRangeXorCount===\PHP_INT_MAX || \count($queries)<$__custosRangeXorCount) {unset($__custosRangeXorCount,$__custosRangeXorKey,$__custosRangeXorValue,$__custosRangeXorQuery,$__custosRangeXorPrefix,$__custosRangeXorPosition,$__custosRangeXorOffset,$__custosRangeXorLength,$__custosRangeXorResult);$out=[];foreach($queries as $query){$mask=0;$slice=array_slice($values,$query[0],$query[1]);foreach($slice as$value){$mask^=$value;}$out[]=$mask;}return $out;}
foreach ($values as $__custosRangeXorKey=>$__custosRangeXorValue) {if (!\is_int($__custosRangeXorValue) || \ReflectionReference::fromArrayElement($values,$__custosRangeXorKey)!==null) {unset($__custosRangeXorCount,$__custosRangeXorKey,$__custosRangeXorValue,$__custosRangeXorQuery,$__custosRangeXorPrefix,$__custosRangeXorPosition,$__custosRangeXorOffset,$__custosRangeXorLength,$__custosRangeXorResult);$out=[];foreach($queries as $query){$mask=0;$slice=array_slice($values,$query[0],$query[1]);foreach($slice as$value){$mask^=$value;}$out[]=$mask;}return $out;}}
foreach ($queries as $__custosRangeXorKey=>$__custosRangeXorQuery) {
if (!\is_array($__custosRangeXorQuery) || \count($__custosRangeXorQuery)!==2 || !\array_key_exists(0,$__custosRangeXorQuery) || !\array_key_exists(1,$__custosRangeXorQuery) || !\is_int($__custosRangeXorQuery[0]) || !\is_int($__custosRangeXorQuery[1]) || $__custosRangeXorQuery[0]<0 || $__custosRangeXorQuery[1]<0 || \ReflectionReference::fromArrayElement($queries,$__custosRangeXorKey)!==null || \ReflectionReference::fromArrayElement($__custosRangeXorQuery,0)!==null || \ReflectionReference::fromArrayElement($__custosRangeXorQuery,1)!==null) {unset($__custosRangeXorCount,$__custosRangeXorKey,$__custosRangeXorValue,$__custosRangeXorQuery,$__custosRangeXorPrefix,$__custosRangeXorPosition,$__custosRangeXorOffset,$__custosRangeXorLength,$__custosRangeXorResult);$out=[];foreach($queries as $query){$mask=0;$slice=array_slice($values,$query[0],$query[1]);foreach($slice as$value){$mask^=$value;}$out[]=$mask;}return $out;}
}
$__custosRangeXorPrefix=array(0);$__custosRangeXorPosition=0;
foreach($values as $__custosRangeXorValue){$__custosRangeXorPrefix[]=$__custosRangeXorPrefix[$__custosRangeXorPosition]^$__custosRangeXorValue;$__custosRangeXorPosition++;}
$__custosRangeXorResult=array();
foreach($queries as $__custosRangeXorQuery){
$__custosRangeXorOffset=$__custosRangeXorQuery[0];$__custosRangeXorLength=$__custosRangeXorQuery[1];
if($__custosRangeXorOffset>=$__custosRangeXorCount || $__custosRangeXorLength===0){$__custosRangeXorResult[]=0;continue;}
if($__custosRangeXorLength>$__custosRangeXorCount-$__custosRangeXorOffset){$__custosRangeXorLength=$__custosRangeXorCount-$__custosRangeXorOffset;}
$__custosRangeXorResult[]=$__custosRangeXorPrefix[$__custosRangeXorOffset+$__custosRangeXorLength]^$__custosRangeXorPrefix[$__custosRangeXorOffset];
}
return $__custosRangeXorResult;
}
