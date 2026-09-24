package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// ------------------------------------------------------

func add_counter(counter *int64, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		*counter++
	}
}

func calculate_counter_wrong(iterNumber int) {

	var wg sync.WaitGroup
	var counter int64
	for i := 0; i < iterNumber; i++ {
		wg.Add(1)
		go add_counter(&counter, &wg)
	}
	wg.Wait()
	fmt.Println(counter)

}

// ------------------------------------------------------

func add_counter_mutex(counter *int64, wg *sync.WaitGroup, mu *sync.RWMutex) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		mu.Lock()
		*counter++
		mu.Unlock()
	}
}

func calculate_counter_mutex(iterNumber int) {

	var mu sync.RWMutex
	var wg sync.WaitGroup
	var counter int64
	for i := 0; i < iterNumber; i++ {
		wg.Add(1)
		go add_counter_mutex(&counter, &wg, &mu)
	}
	wg.Wait()
	fmt.Println(counter)

}

// ------------------------------------------------------

func add_counter_atomicity(counter *uint64, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		atomic.AddUint64(counter, 1)
	}
}

func calculate_counter_atomicy(iterNumber int) {
	var wg sync.WaitGroup
	var counter uint64
	for i := 0; i < iterNumber; i++ {
		wg.Add(1)
		go add_counter_atomicity(&counter, &wg)
	}
	wg.Wait()
	fmt.Println(counter)

}

// ------------------------------------------------------
