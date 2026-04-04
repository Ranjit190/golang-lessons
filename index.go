package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int
	luck  sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer func() {

		p.luck.Unlock()
		wg.Done()
	}()
	p.luck.Lock()
	p.views++
}

func main() {
	p := post{views: 0}
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go p.inc(&wg)
	}
	wg.Wait()

	fmt.Printf("Views: %d\n", p.views)
}
