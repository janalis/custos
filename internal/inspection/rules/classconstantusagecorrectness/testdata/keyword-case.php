<?php
namespace Billing {
    class Invoice {}
}

namespace App {
    use Billing\invoice;
    use Billing\Invoice as Bill;

    class Report
    {
        public function names()
        {
            return [
                <error descr="Write the class name as declared: its letter case differs, so ::class returns the wrong string.">invoice</error>::CLASS,
                BILL::Class,
                Bill::CLASS,
                SELF::CLASS,
                Static::class,
            ];
        }
    }
}
