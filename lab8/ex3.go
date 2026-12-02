package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

const (
	Client = iota
	Op
	Ack
)

type ID struct{ ts, from int }

type Msg struct {
	kind int
	id   ID
	from int
	ts   int
	key  string
	val  int
}

type Node struct {
	id    int
	clock int
	queue []Msg
	acks  map[ID]int
	store map[string]int
	log   []Msg
	inbox chan Msg
	out   []chan Msg
	wg    *sync.WaitGroup
}

func link(dst chan Msg) chan Msg {
	c := make(chan Msg, 1000)
	go func() {
		for m := range c {
			time.Sleep(time.Duration(rand.IntN(5)) * time.Millisecond)
			dst <- m
		}
	}()
	return c
}

func (p *Node) bcast(m Msg) {
	for _, c := range p.out {
		c <- m
	}
}

func (p *Node) run() {
	for m := range p.inbox {
		switch m.kind {
		case Client:
			p.clock++
			p.bcast(Msg{Op, ID{p.clock, p.id}, p.id, p.clock, m.key, m.val})
		case Op:
			p.clock = max(p.clock, m.ts) + 1
			p.queue = append(p.queue, m)
			slices.SortFunc(p.queue, func(a, b Msg) int {
				return cmp.Or(cmp.Compare(a.id.ts, b.id.ts), cmp.Compare(a.id.from, b.id.from))
			})
			p.bcast(Msg{Ack, m.id, p.id, p.clock, "", 0})
		case Ack:
			p.clock = max(p.clock, m.ts) + 1
			p.acks[m.id]++
		}

		for len(p.queue) > 0 && p.acks[p.queue[0].id] == len(p.out) {
			w := p.queue[0]
			p.store[w.key] = w.val
			p.log = append(p.log, w)
			delete(p.acks, w.id)
			p.queue = p.queue[1:]
			p.wg.Done()
		}
	}
}

func main() {
	n, k := 4, 3
	var wg sync.WaitGroup
	wg.Add(n * n * k)

	nodes := make([]*Node, n)
	for i := range n {
		nodes[i] = &Node{i, 0, nil, map[ID]int{}, map[string]int{}, nil, make(chan Msg, 1000), nil, &wg}
	}
	for _, p := range nodes {
		for _, q := range nodes {
			p.out = append(p.out, link(q.inbox))
		}
		go p.run()
	}

	for _, p := range nodes {
		go func() {
			for v := range k {
				time.Sleep(time.Duration(rand.IntN(10)) * time.Millisecond)
				p.inbox <- Msg{kind: Client, key: "x", val: 10*p.id + v}
			}
		}()
	}

	wg.Wait()

	for _, p := range nodes {
		fmt.Printf("nodul %d:", p.id)
		for _, w := range p.log {
			fmt.Printf(" (%d,%d)x=%d", w.id.ts, w.id.from, w.val)
		}
		fmt.Printf("  x final=%d\n", p.store["x"])
	}

	same := true
	for _, p := range nodes {
		same = same && slices.Equal(p.log, nodes[0].log)
	}
	fmt.Println("aceeasi ordine pe toate nodurile:", same)
}
