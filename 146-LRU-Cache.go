
type LRUCache struct {
    cap int
}

type Node struct {
    key  int
    val  int
    next *Node
    prev *Node
}

var mp = make(map[int]*Node, 0)
var head, tail *Node

func Constructor(capacity int) LRUCache {
    mp = make(map[int]*Node, capacity)
    head, tail = nil, nil
    return LRUCache{
        cap: capacity,
    }
}

func (this *LRUCache) Get(key int) int {
    node, exists := mp[key]
    if !exists {
        return -1
    }

    remove(node)
    insert(node)

    return node.val
}

func (this *LRUCache) Put(key int, value int) {
    node, exists := mp[key]
    if !exists {

        if len(mp) == this.cap {
            delete(mp, head.key)
            remove(head)
        }

        mp[key] = &Node{
            key: key,
            val: value,
        }

        insert(mp[key])
    } else {
        node.val = value
        remove(node)
        insert(node)
    }
}

func insert(node *Node) {
    if head == nil {
        head = node
        tail = node
    } else {
        tail.next = node
        node.prev = tail
        tail = node
    }
}

func remove(node *Node) {

    if node == head  && node != tail {
        head = node.next
        head.prev = nil
        node.next = nil
        node.prev = nil
        return
    } 

    if node == tail && node != head {
        tail = tail.prev
        tail.next = nil 
        node.next = nil
        node.prev = nil
        return
    }

    if node == head && node == tail {
        head = nil
        tail = nil
        return
    } 

    prev := node.prev
    nxt := node.next

    prev.next = nxt
    nxt.prev = prev

    node.next = nil
    node.prev = nil
}
