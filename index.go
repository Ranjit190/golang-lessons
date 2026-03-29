package main

import (
	"fmt"
	"sync"
)

func task(data int, wg *sync.WaitGroup) {
	wg.Done()
	fmt.Println("task", data)
}

func main() {
	wg := sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go task(i, &wg)
	}
	wg.Wait()
}
