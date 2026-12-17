<?php

namespace Catalog {
    class Product {}
    class Variant {}
}

namespace Storefront {
    use Catalog\product;
    use Catalog\Variant as Option;

    return [
        <error descr="Write the class name as declared: its letter case differs, so ::class returns the wrong string.">Product</error>::class,
        OPTION::class,
        Option::class,
        <error descr="Write the class name as declared: its letter case differs, so ::class returns the wrong string.">Widgets\banner</error>::class,
        Widgets\Banner::class,
        Unknown\Thing::class,
        missing::class,
    ];
}

namespace Storefront\Widgets {
    use Catalog\Product;

    class Banner {}

    return [
        Product::class,
        product::class,
        banner::class,
    ];
}

namespace Checkout {
    use Storefront\Widgets as W;
    use Storefront\Widgets\Banner as Promo;

    class Cart
    {
        public function names($obj)
        {
            return [
                W\Banner::class,
                <error descr="Write the class name as declared: its letter case differs, so ::class returns the wrong string.">W\BANNER</error>::class,
                <error descr="Write the class name as declared: its letter case differs, so ::class returns the wrong string.">\arrayobject</error>::class,
                \ArrayObject::class,
                Promo::class,
                self::class,
                static::class,
                parent::class,
                $obj::class,
                SELF::class,
            ];
        }
    }
}
