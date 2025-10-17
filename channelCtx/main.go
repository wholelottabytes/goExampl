package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wg := &sync.WaitGroup{}
	toNum := make(chan int, 5)
	fromNum := make(chan int, 5)
	go func() {
		for i := 0; i < 1000; i++ {
			if i == 500 {
				cancel()
			}
			toNum <- i
		}
		close(toNum)
	}()
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(ctx, toNum, fromNum)
		}()
	}

	go func() {
		wg.Wait()
		close(fromNum)
	}()
	count := 0
	for n := range fromNum {
		count++
		fmt.Println(n)
	}
	fmt.Println(count)
}

func worker(ctx context.Context, toProcess <-chan int, proccesed chan<- int) {
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-toProcess:
			if !ok {
				return
			}
			time.Sleep(time.Millisecond)
			proccesed <- v * v
		}
	}
}
