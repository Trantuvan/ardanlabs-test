package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var data []string
var rwMutex sync.RWMutex

func main() {
	var wgWriter, wgReader sync.WaitGroup
	stop := make(chan struct{})

	wgWriter.Go(func() {
		for i := range 10 {
			writer(i)
		}
	})

	for i := range 8 {
		wgReader.Go(func() {
			for {
				select {
				case <-stop:
					fmt.Printf("%d : Stop Reading\n", i)
					return
				default:
					reader(i)
				}
			}
		})
	}

	wgWriter.Wait()
	close(stop)
	wgReader.Wait()
	fmt.Println("Program Complete")
}

func writer(i int) {
	rwMutex.Lock()
	defer rwMutex.Unlock()

	time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
	fmt.Println("**********>: Performing Write")
	data = append(data, fmt.Sprintf("String: %d", i))
}

func reader(id int) {
	rwMutex.RLock()
	defer rwMutex.RUnlock()

	time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)
	fmt.Printf("%d : Performing Read : Length[%d]\n", id, len(data))
}
