<?php function windows(array $values,int $width){
$__custosWindowProductCount=\count($values);
if($width>0&&$width>$__custosWindowProductCount){return array();}
if($__custosWindowProductCount<2||$__custosWindowProductCount===\PHP_INT_MAX||$width<2){unset($__custosWindowProductCount,$__custosWindowProductValues,$__custosWindowProductKey,$__custosWindowProductValue,$__custosWindowProductGlobal,$__custosWindowProductProduct,$__custosWindowProductZeros,$__custosWindowProductIndex,$__custosWindowProductOutgoing,$__custosWindowProductIncoming,$__custosWindowProductResult);$result=[];for($i=0;$i<=count($values)-$width;$i++){$slice=array_slice($values,$i,$width);$result[]=array_product($slice);}return $result;}
$__custosWindowProductGlobal=1;
foreach($values as $__custosWindowProductKey=>$__custosWindowProductValue){
if(!\is_int($__custosWindowProductValue)||$__custosWindowProductValue<0||\ReflectionReference::fromArrayElement($values,$__custosWindowProductKey)!==null){unset($__custosWindowProductCount,$__custosWindowProductValues,$__custosWindowProductKey,$__custosWindowProductValue,$__custosWindowProductGlobal,$__custosWindowProductProduct,$__custosWindowProductZeros,$__custosWindowProductIndex,$__custosWindowProductOutgoing,$__custosWindowProductIncoming,$__custosWindowProductResult);$result=[];for($i=0;$i<=count($values)-$width;$i++){$slice=array_slice($values,$i,$width);$result[]=array_product($slice);}return $result;}
if($__custosWindowProductValue!==0){if($__custosWindowProductGlobal>\intdiv(\PHP_INT_MAX,$__custosWindowProductValue)){unset($__custosWindowProductCount,$__custosWindowProductValues,$__custosWindowProductKey,$__custosWindowProductValue,$__custosWindowProductGlobal,$__custosWindowProductProduct,$__custosWindowProductZeros,$__custosWindowProductIndex,$__custosWindowProductOutgoing,$__custosWindowProductIncoming,$__custosWindowProductResult);$result=[];for($i=0;$i<=count($values)-$width;$i++){$slice=array_slice($values,$i,$width);$result[]=array_product($slice);}return $result;}$__custosWindowProductGlobal*=$__custosWindowProductValue;}
}
$__custosWindowProductValues=\array_values($values);$__custosWindowProductProduct=1;$__custosWindowProductZeros=0;
for($__custosWindowProductIndex=0;$__custosWindowProductIndex<$width;$__custosWindowProductIndex++){if($__custosWindowProductValues[$__custosWindowProductIndex]===0){$__custosWindowProductZeros++;}else{$__custosWindowProductProduct*=$__custosWindowProductValues[$__custosWindowProductIndex];}}
$__custosWindowProductResult=array($__custosWindowProductZeros>0?0:$__custosWindowProductProduct);
for($__custosWindowProductIndex=$width;$__custosWindowProductIndex<$__custosWindowProductCount;$__custosWindowProductIndex++){
$__custosWindowProductOutgoing=$__custosWindowProductValues[$__custosWindowProductIndex-$width];if($__custosWindowProductOutgoing===0){$__custosWindowProductZeros--;}else{$__custosWindowProductProduct=\intdiv($__custosWindowProductProduct,$__custosWindowProductOutgoing);}
$__custosWindowProductIncoming=$__custosWindowProductValues[$__custosWindowProductIndex];if($__custosWindowProductIncoming===0){$__custosWindowProductZeros++;}else{$__custosWindowProductProduct*=$__custosWindowProductIncoming;}
$__custosWindowProductResult[]=$__custosWindowProductZeros>0?0:$__custosWindowProductProduct;
}
return $__custosWindowProductResult;
}
