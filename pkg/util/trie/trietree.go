package trie

type TrieTree struct {
	root *TrieNode
}

type TrieNode struct {
	children map[string]*TrieNode
	value    interface{}
}

func append(nd *TrieNode, key []string, value interface{}) *TrieNode {
	if key == nil || len(key) == 0 {
		newNd := new(TrieNode)
		newNd.children = nil
		newNd.value = value
		return newNd
	}

	if nd == nil {
		nd = new(TrieNode)
	}

	if nd.children == nil {
		nd.children = make(map[string]*TrieNode)
	}

	nd.children[key[0]] = append(nd.children[key[0]], key[1:], value)
	return nd
}

func dump(nd *TrieNode) interface{} {
	if nd.value != nil {
		return nd.value
	}

	result := make(map[string]interface{})
	if nd.children != nil {
		for k, v := range nd.children {
			result[k] = dump(v)
		}
	}

	return result
}

func NewTrieTree() *TrieTree {
	tree := new(TrieTree)
	tree.root = new(TrieNode)
	return tree
}

func (t *TrieTree) Append(key []string, value interface{}) {
	t.root = append(t.root, key, value)
}

func (t *TrieTree) Dump() map[string]interface{} {
	result := dump(t.root)
	if v, ok := result.(map[string]interface{}); ok {
		return v
	}

	return nil
}
