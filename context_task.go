package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const taskTimeout time.Duration = time.Second * 30

func processer(id int, job int, stopChan <-chan struct{}) bool {
	done := make(chan struct{})

	worker := func(job int) {
		fmt.Println("Started processing the task", job)
		time.Sleep(time.Duration(job) * time.Second)
		fmt.Println("Ended processing, job:", job)
		close(done)
	}

	go worker(job)

	timer := time.After(time.Duration(5) * time.Second)

	select {

	case <-stopChan:
		fmt.Println("Processing was closed.")
		return false

	case <-timer:
		fmt.Println("Processing was interrapted by timeout.", job)
		return true

	case <-done:
		fmt.Println("Processing was finished.", job)
		return true
	}
}

func contextWorker(id int, jobs <-chan int, stopCh <-chan struct{}, wg *sync.WaitGroup) {

	defer wg.Done()

	for {
		select {
		case <-stopCh:
			return
		case job, ok := <-jobs:

			if !ok {
				return
			}

			if !processer(id, job, stopCh) {
				fmt.Println("Worker stops")
				return
			}

		}
	}
}

func context_main() {

	workersNumber := 3
	stopChan := make(chan struct{})
	jobChan := make(chan int, 3)
	var wg sync.WaitGroup

	for i := 1; i <= workersNumber; i++ {
		wg.Add(1)
		go contextWorker(i, jobChan, stopChan, &wg)
	}

	go func() {
		for i := 0; i < 30; i++ {
			n := rand.IntN(10) + 1
			select {
			case <-stopChan:
				return
			case jobChan <- n:
			}
		}

	}()
	time.Sleep(taskTimeout)
	close(stopChan)

	wg.Wait()
	fmt.Println("Ther workers have finished their work.")

}
