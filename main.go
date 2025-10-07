package main

import (
	"fmt"
)

const SIZE = 5

type Node struct {
	Val string 
	Left *Node
	Right *Node
}

type Queue struct {
	Head *Node
	Tail *Node
	Length int 
}

type Cache struct {
	Queue Queue
	Hash Hash
}

func NewCache() Cache{
	return Cache{Queue: NewQueue(), Hash: Hash{}}
}

func NewQueue() Queue {
	head := &Node{}
	tail := &Node{}

	head.Right = tail 
	tail.Left = head

	return Queue{Head: head, Tail: tail} 
}

// verifies if the given string is present in cache
// If found, moves the node to the front (most recently used)
// If not found, adds new node to the front
// If the cache exceeds SIZE, the least recently used element is removed.
func (c* Cache) Check(str string){ 
	node := &Node{}

	if val, ok := c.Hash[str]; ok {
		node = c.Remove(val)
	} else {
		node = &Node{Val: str}
	}
	c.Add(node)  
	c.Hash[str] = node  
}

func (c* Cache) Remove(node *Node) *Node {
	fmt.Printf("remove : %s\n", node.Val)
	leftNode := node.Left
	rightNode := node.Right
	
	leftNode.Right = rightNode
	rightNode.Left = leftNode

	c.Queue.Length -=1 
	delete(c.Hash, node.Val) 

	return node
	
}

func (c* Cache) Add(node *Node){
	fmt.Printf("add : %s\n", node.Val)
	temp := c.Queue.Head.Right 
	
	c.Queue.Head.Right = node  
	node.Right = temp
	temp.Left = node

	c.Queue.Length += 1
	if c.Queue.Length > SIZE {
		c.Remove(c.Queue.Tail.Left)   
	}
}

func (c *Cache) Display(){
	c.Queue.Display()
}

func (q *Queue) Display() {
	node := q.Head.Right  
	fmt.Printf("%d - [", q.Length)

	for i:=0; i<q.Length; i++ {
		fmt.Printf("{%s}", node.Val)
		if i<q.Length - 1 {
			fmt.Printf("<--->")
		}
		node = node.Right
	}
	fmt.Println("]")
}

type Hash map[string]*Node


func main(){
	fmt.Println("start cache")
	cache := NewCache()
	req := []string{
		"google.com",
		"youtube.com",
		"linkedin.com",
		"chat.openai.com",
		"github.com",
		"twitter.com",      
		"linkedin.com",     
	}
	for _, word := range req{
		cache.Check(word)
		cache.Display()
		fmt.Println("")
	}
}