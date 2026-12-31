package main

import (
	"fmt"
	"sync"
)

var counter int

func main() {
	const grs = 2

	var wg sync.WaitGroup
	wg.Add(grs)

	for range grs {
		go func() {
			defer wg.Done()
			for range 2 {
				value := counter
				value++
				fmt.Println("before write modified counter back")
				counter = value
			}
		}()
	}

	wg.Wait()
	fmt.Println("Final Counter:", counter)
}
