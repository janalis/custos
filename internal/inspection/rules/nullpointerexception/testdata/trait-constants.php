<?php
trait OptionalNode {
    public const self|null NODE = null;
}

class TreeNode {
    use OptionalNode;
    public function label(): string { return 'node'; }
}

class LeafNode extends TreeNode {}

function readNode() {
    $node = LeafNode::NODE;
    return <warning descr="Check for null before dereferencing: this value may be null.">$node</warning>->label();
}

function readCheckedNode() {
    $node = TreeNode::NODE;
    if ($node !== null) {
        return $node->label();
    }
    return '';
}
