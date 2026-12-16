<?php
namespace Dice {
    // user helper whose arguments are (max, min)
    function mt_rand($max, $min) { return \mt_rand($min, $max); }

    function roll()
    {
        return [
            mt_rand(6, 1),
            Legacy\rand(6, 1),
            <error descr="Swap the bounds: the minimum is greater than the maximum.">\MT_RAND(6, 1)</error>,
            <error descr="Swap the bounds: the minimum is greater than the maximum.">Random_Int(6, 1)</error>,
        ];
    }
}

namespace Cards {
    use function Dice\mt_rand;

    function draw()
    {
        return [mt_rand(52, 1), <error descr="Swap the bounds: the minimum is greater than the maximum.">RAND(52, 1)</error>];
    }
}
