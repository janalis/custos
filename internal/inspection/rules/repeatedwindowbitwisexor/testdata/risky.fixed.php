<?php function windows(array $values,int $width){
$__custosWindowXorCount=\count($values);
if($width>0&&$width>$__custosWindowXorCount){return array();}
if($__custosWindowXorCount<2||$__custosWindowXorCount===\PHP_INT_MAX||$width<2){unset($__custosWindowXorCount,$__custosWindowXorValues,$__custosWindowXorKey,$__custosWindowXorValue,$__custosWindowXorMask,$__custosWindowXorIndex,$__custosWindowXorResult);$result=[];for($i=0;$i<=count($values)-$width;$i++){$mask=0;foreach(array_slice($values,$i,$width) as $value){$mask^=$value;}$result[]=$mask;}return $result;}
foreach($values as $__custosWindowXorKey=>$__custosWindowXorValue){if(!\is_int($__custosWindowXorValue)||\ReflectionReference::fromArrayElement($values,$__custosWindowXorKey)!==null){unset($__custosWindowXorCount,$__custosWindowXorValues,$__custosWindowXorKey,$__custosWindowXorValue,$__custosWindowXorMask,$__custosWindowXorIndex,$__custosWindowXorResult);$result=[];for($i=0;$i<=count($values)-$width;$i++){$mask=0;foreach(array_slice($values,$i,$width) as $value){$mask^=$value;}$result[]=$mask;}return $result;}}
$__custosWindowXorValues=\array_values($values);$__custosWindowXorMask=0;
for($__custosWindowXorIndex=0;$__custosWindowXorIndex<$width;$__custosWindowXorIndex++){$__custosWindowXorMask^=$__custosWindowXorValues[$__custosWindowXorIndex];}
$__custosWindowXorResult=array($__custosWindowXorMask);
for($__custosWindowXorIndex=$width;$__custosWindowXorIndex<$__custosWindowXorCount;$__custosWindowXorIndex++){$__custosWindowXorMask^=$__custosWindowXorValues[$__custosWindowXorIndex-$width];$__custosWindowXorMask^=$__custosWindowXorValues[$__custosWindowXorIndex];$__custosWindowXorResult[]=$__custosWindowXorMask;}
return $__custosWindowXorResult;
}