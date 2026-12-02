package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

const (
	Read = iota
	Write
	Move
	Grant
	Sync
	Update
)

type Msg struct {
	kind  int
	key   string
	val   int
	from  int
	reply chan int
}

type Node struct {
	id      int
	store   map[string]int
	owner   map[string]int
	pending map[string][]Msg
	inbox   chan Msg
	out     []chan Msg
}

func link(dst chan Msg) chan Msg {
	c := make(chan Msg, 100)
	go func() {
		for m := range c {
			time.Sleep(time.Duration(rand.IntN(20)) * time.Millisecond)
			dst <- m
		}
	}()
	return c
}

func (p *Node) run() {
	for m := range p.inbox {
		switch m.kind {
		case Read:
			m.reply <- p.store[m.key]
		case Write:
			if p.owner[m.key] == p.id {
				p.store[m.key] = m.val
				fmt.Printf("W3 nodul %d a scris local %s=%d\n", p.id, m.key, m.val)
				m.reply <- 0
				break
			}
			p.pending[m.key] = append(p.pending[m.key], m)
			if len(p.pending[m.key]) == 1 {
				fmt.Printf("nodul %d cere obiectul %s de la nodul %d\n", p.id, m.key, p.owner[m.key])
				p.out[p.owner[m.key]] <- Msg{Move, m.key, 0, p.id, nil}
			}
		case Move:
			if p.owner[m.key] != p.id {
				fmt.Printf("nodul %d trimite cererea pentru %s mai departe la nodul %d\n", p.id, m.key, p.owner[m.key])
				p.out[p.owner[m.key]] <- m
				break
			}
			p.owner[m.key] = m.from
			fmt.Printf("W2 nodul %d -> nodul %d: devine primar pentru %s\n", p.id, m.from, m.key)
			p.out[m.from] <- Msg{Grant, m.key, p.store[m.key], p.id, nil}
		case Grant:
			p.owner[m.key] = p.id
			p.store[m.key] = m.val
			for _, w := range p.pending[m.key] {
				p.store[m.key] = w.val
				fmt.Printf("W3 nodul %d a scris local %s=%d\n", p.id, m.key, w.val)
				w.reply <- 0
			}
			delete(p.pending, m.key)
		case Sync:
			acks := make(chan int, 100)
			cnt := 0
			for key, o := range p.owner {
				if o == p.id {
					for j, c := range p.out {
						if j != p.id {
							fmt.Printf("W4 nodul %d -> nodul %d: %s=%d\n", p.id, j, key, p.store[key])
							c <- Msg{Update, key, p.store[key], p.id, acks}
							cnt++
						}
					}
				}
			}
			go func() {
				for range cnt {
					fmt.Printf("W5 nodul %d -> nodul %d\n", <-acks, p.id)
				}
				m.reply <- 0
			}()
		case Update:
			p.store[m.key] = m.val
			p.owner[m.key] = m.from
			m.reply <- p.id
		}
	}
}

func (p *Node) write(key string, val int) {
	r := make(chan int)
	p.inbox <- Msg{Write, key, val, p.id, r}
	<-r
}

func (p *Node) read(key string) int {
	r := make(chan int)
	p.inbox <- Msg{Read, key, 0, p.id, r}
	return <-r
}

func (p *Node) sync() {
	r := make(chan int)
	p.inbox <- Msg{Sync, "", 0, p.id, r}
	<-r
}

func cluster(n int, owner map[string]int) []*Node {
	nodes := make([]*Node, n)
	for i := range n {
		o := map[string]int{}
		for k, v := range owner {
			o[k] = v
		}
		nodes[i] = &Node{i, map[string]int{}, o, map[string][]Msg{}, make(chan Msg, 100), nil}
	}
	for _, p := range nodes {
		for _, q := range nodes {
			p.out = append(p.out, link(q.inbox))
		}
		go p.run()
	}
	return nodes
}

func show(label string, nodes []*Node, key string) {
	vals := []int{}
	for _, p := range nodes {
		vals = append(vals, p.read(key))
	}
	fmt.Printf("%s R(%s) pe fiecare nod: %v\n\n", label, key, vals)
}

func main() {
	nodes := cluster(4, map[string]int{"x": 1})

	nodes[2].write("x", 1)
	nodes[2].write("x", 2)
	nodes[2].write("x", 3)
	show("inainte de sincronizare", nodes, "x")
	nodes[2].sync()
	show("dupa sincronizare", nodes, "x")

	nodes[0].write("x", 10)
	nodes[0].sync()
	show("dupa sincronizare", nodes, "x")

	nodes[3].write("x", 20)
	show("inainte de sincronizare", nodes, "x")
	nodes[3].sync()
	show("dupa sincronizare", nodes, "x")
}
