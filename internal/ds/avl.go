package ds

import "car_rental_course/internal/domain"

type avlNode struct {
	client *domain.Client
	left   *avlNode
	right  *avlNode
	height int
}

type ClientAVL struct {
	root *avlNode
}

func (tree *ClientAVL) Insert(client domain.Client) bool {
	inserted := false
	tree.root, inserted = insertAVL(tree.root, &client)
	return inserted
}

func (tree *ClientAVL) Delete(license string) bool {
	deleted := false
	tree.root, deleted = deleteAVL(tree.root, license)
	return deleted
}

func (tree *ClientAVL) Find(license string) *domain.Client {
	current := tree.root
	for current != nil {
		switch {
		case license < current.client.LicenseNumber:
			current = current.left
		case license > current.client.LicenseNumber:
			current = current.right
		default:
			return current.client
		}
	}
	return nil
}

func (tree *ClientAVL) Clear() {
	tree.root = nil
}

func (tree *ClientAVL) IsEmpty() bool {
	return tree.root == nil
}

func (tree *ClientAVL) PostOrder(visit func(*domain.Client)) {
	postOrder(tree.root, visit)
}

func (tree *ClientAVL) ToSlicePostOrder() []domain.Client {
	var result []domain.Client
	tree.PostOrder(func(client *domain.Client) {
		result = append(result, *client)
	})
	return result
}

func insertAVL(node *avlNode, client *domain.Client) (*avlNode, bool) {
	if node == nil {
		return &avlNode{client: client, height: 1}, true
	}
	var inserted bool
	if client.LicenseNumber < node.client.LicenseNumber {
		node.left, inserted = insertAVL(node.left, client)
	} else if client.LicenseNumber > node.client.LicenseNumber {
		node.right, inserted = insertAVL(node.right, client)
	} else {
		return node, false
	}
	return rebalance(node), inserted
}

func deleteAVL(node *avlNode, license string) (*avlNode, bool) {
	if node == nil {
		return nil, false
	}
	var deleted bool
	if license < node.client.LicenseNumber {
		node.left, deleted = deleteAVL(node.left, license)
	} else if license > node.client.LicenseNumber {
		node.right, deleted = deleteAVL(node.right, license)
	} else {
		deleted = true
		if node.left == nil {
			return node.right, true
		}
		if node.right == nil {
			return node.left, true
		}
		successor := minNode(node.right)
		node.client = successor.client
		node.right, _ = deleteAVL(node.right, successor.client.LicenseNumber)
	}
	return rebalance(node), deleted
}

func postOrder(node *avlNode, visit func(*domain.Client)) {
	if node == nil {
		return
	}
	postOrder(node.left, visit)
	postOrder(node.right, visit)
	visit(node.client)
}

func minNode(node *avlNode) *avlNode {
	for node.left != nil {
		node = node.left
	}
	return node
}

func height(node *avlNode) int {
	if node == nil {
		return 0
	}
	return node.height
}

func updateHeight(node *avlNode) {
	leftHeight := height(node.left)
	rightHeight := height(node.right)
	if leftHeight > rightHeight {
		node.height = leftHeight + 1
	} else {
		node.height = rightHeight + 1
	}
}

func balanceFactor(node *avlNode) int {
	if node == nil {
		return 0
	}
	return height(node.right) - height(node.left)
}

func rebalance(node *avlNode) *avlNode {
	if node == nil {
		return nil
	}
	updateHeight(node)
	balance := balanceFactor(node)
	if balance == 2 {
		if balanceFactor(node.right) < 0 {
			node.right = rotateRight(node.right)
		}
		return rotateLeft(node)
	}
	if balance == -2 {
		if balanceFactor(node.left) > 0 {
			node.left = rotateLeft(node.left)
		}
		return rotateRight(node)
	}
	return node
}

func rotateLeft(node *avlNode) *avlNode {
	pivot := node.right
	node.right = pivot.left
	pivot.left = node
	updateHeight(node)
	updateHeight(pivot)
	return pivot
}

func rotateRight(node *avlNode) *avlNode {
	pivot := node.left
	node.left = pivot.right
	pivot.right = node
	updateHeight(node)
	updateHeight(pivot)
	return pivot
}
