<?php
class HookChecks {
    public mixed $p {
        get {
            return isset(<error descr="Define '$missing' before checking it: it is not defined in this scope.">$missing</error>);
        }
        set {
            if (isset($value)) { consume($value); }
        }
    }
}
