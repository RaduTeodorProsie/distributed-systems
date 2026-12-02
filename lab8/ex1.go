package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

const (
	Read = iota
	Write
	Forward
	Update
	Done
)

type Msg struct {
	kind  int
	key   string
	val   int
	from  int
	reply chan int
}

type Node struct {
	id       int
	blocking bool
	store    map[string]int
	primary  map[string]int
	inbox    chan Msg
	out      []chan Msg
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
			fmt.Printf("W1 client -> nodul %d: %s=%d\n", p.id, m.key, m.val)
			fmt.Printf("W2 nodul %d -> primarul %d\n", p.id, p.primary[m.key])
			p.out[p.primary[m.key]] <- Msg{Forward, m.key, m.val, p.id, m.reply}
		case Forward:
			p.store[m.key] = m.val
			acks := make(chan int, len(p.out))
			for j, c := range p.out {
				if j != p.id {
					fmt.Printf("W3 primarul %d -> nodul %d\n", p.id, j)
					c <- Msg{Update, m.key, m.val, p.id, acks}
				}
			}
			go func() {
				if p.blocking {
					for range len(p.out) - 1 {
						<-acks
					}
				}
				fmt.Printf("W5 primarul %d -> nodul %d\n", p.id, m.from)
				p.out[m.from] <- Msg{Done, m.key, m.val, p.id, m.reply}
			}()
		case Update:
			p.store[m.key] = m.val
			fmt.Printf("W4 nodul %d -> primarul %d\n", p.id, m.from)
			m.reply <- p.id
		case Done:
			m.reply <- 0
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

func cluster(n int, blocking bool, primary map[string]int) []*Node {
	nodes := make([]*Node, n)
	for i := range n {
		nodes[i] = &Node{i, blocking, map[string]int{}, primary, make(chan Msg, 100), nil}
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
	fmt.Printf("%s R(%s) pe fiecare nod: %v\n", label, key, vals)
}

func main() {
	for _, blocking := range []bool{true, false} {
		fmt.Printf("--- blocant=%v\n", blocking)
		nodes := cluster(4, blocking, map[string]int{"x": 1, "y": 3})

		nodes[0].write("x", 5)
		show("dupa scriere", nodes, "x")

		nodes[2].write("y", 7)
		show("dupa scriere", nodes, "y")

		time.Sleep(100 * time.Millisecond)
		show("mai tarziu", nodes, "x")
		show("mai tarziu", nodes, "y")
	}
}
