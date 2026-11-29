<?php function digests(array $items){$text='stable';foreach($items as$item){$digest=<warning descr="Avoid repeatedly hashing unchanged text; reuse the digest when valid.">sha1($text)</warning>;}}
