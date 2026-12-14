package main

import (
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	n := flag.Int("n", 1000, "количество исполняемых горутин")
	flag.Parse()

	var memStatsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&memStatsBefore)

	memStats, duration := testGoroutines(*n)

	finalStackInuse := float64(memStats.StackInuse - memStatsBefore.StackInuse)
	fmt.Printf("Duration: %.2fms (%.2fns per goroutine)\n", float64(duration)/float64(time.Millisecond), float64(duration)/float64(*n)/float64(time.Nanosecond))
	fmt.Printf("StackInuse: %.2fMB (%.2fKB per goroutine)\n", finalStackInuse/float64(1<<20), finalStackInuse/float64(*n)/float64(1<<10))
	fmt.Printf("HeapAlloc: %.2fMB\n", float64(memStats.HeapAlloc-memStatsBefore.HeapAlloc)/float64(1<<20))
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Goroutines alive:", runtime.NumGoroutine())
}

func testGoroutines(n int) (runtime.MemStats, time.Duration) {
	var m runtime.MemStats
	var wg sync.WaitGroup
	block := make(chan struct{})

	wg.Add(n)
	before := time.Now()
	for range n {
		go func() {
			defer wg.Done()
			<-block
		}()
	}
	duration := time.Since(before)
	runtime.ReadMemStats(&m)
	fmt.Println("Goroutines executed:", runtime.NumGoroutine())
	close(block)
	wg.Wait()

	return m, duration
}
