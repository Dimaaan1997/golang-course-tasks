package main

import (
	"fmt"
	"sync"
	"time"
	// "time"
)

func jobsGenerator(taskNum int) <-chan int {
	// генерируем задачи и кладем из в канал джобс

	JobChannel := make(chan int, 2)
	// defer close(JobChannel)

	go func(taskChan chan<- int) {
		defer close(JobChannel)
		for number := 0; number < taskNum; number++ {

			JobChannel <- number
			fmt.Println("Положили число", number, "в канал")
			// time.Sleep(dur * time.Second)
		}
	}(JobChannel)

	// Внутренняя функция для чтения из одного канала и отправки в общий
	return JobChannel
}

func powerTwo(jobsChan <-chan int, resultChan chan<- int, wg *sync.WaitGroup, sleepSeconds int64, heavyJobSlot chan struct{}) {
	delay := time.Duration(sleepSeconds) * time.Second
	defer wg.Done()
	for number := range jobsChan {

		heavyJobSlot <- struct{}{} // заняли канал, если канал занят, то тогда здесь блокируется выполнение
		time.Sleep(delay)
		powerNumber := number * number
		<-heavyJobSlot // освободили канал

		resultChan <- powerNumber
		fmt.Println("Положили квадрат числа в результат", powerNumber, number)
	}

}

func multNumber(mult int, jobChan <-chan int, resultChan chan<- int, wg *sync.WaitGroup, sleepSeconds int64, heavyJobSlot chan struct{}) {
	delay := time.Duration(sleepSeconds) * time.Second
	defer wg.Done()
	for number := range jobChan {

		heavyJobSlot <- struct{}{} // заняли канал, если канал занят, то тогда здесь блокируется выполнение
		time.Sleep(delay)
		MultNumber := number * mult
		<-heavyJobSlot // освоболили канал

		resultChan <- MultNumber
		fmt.Println("Положили умножение числа в результат", MultNumber, number)
	}
}

func resultPrinter(resultChan <-chan int) {
	for result := range resultChan {
		fmt.Println("Такой получился результат", result)
	}
}

func main_generator_pool() {

	var wg sync.WaitGroup

	resultChan := make(chan int)
	haavyJobSlot := make(chan struct{}, 1)
	jobChan := jobsGenerator(10)

	wg.Add(2)
	go powerTwo(jobChan, resultChan, &wg, 1, haavyJobSlot)
	go multNumber(100, jobChan, resultChan, &wg, 2, haavyJobSlot)

	go resultPrinter(resultChan)

	wg.Wait()
	close(resultChan)

}
