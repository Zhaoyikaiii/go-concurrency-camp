// L1-17 等价二叉树
package exercise

type Tree struct {
	Value       int
	Left, Right *Tree
}

func Walk(tree *Tree, out chan<- int) {
	panic("TODO: Walk")
}

func Same(a, b *Tree) bool {
	panic("TODO: Same")
}
