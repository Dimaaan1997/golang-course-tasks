package main

import (
	"fmt"
	"sync"
	"time"
)

const myTimeout = 1 * time.Second

func myWorker(
	id int,
	jobs <-chan int,
	stopCh <-chan struct{},
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	fmt.Printf("Воркер %d запущен\n", id)

	for {
		// Ожидаем задание или сигнал остановки.
		select {
		case <-stopCh:
			fmt.Printf("Воркер %d остановлен\n", id)
			return

		case job, ok := <-jobs:
			if !ok {
				fmt.Printf("Воркер %d: канал jobs закрыт\n", id)
				return
			}

			fmt.Printf("Воркер %d: начал задание %d\n", id, job)

			// Обрабатываем задание с ограничением по времени.
			if !processJob(id, job, stopCh) {
				fmt.Printf("Воркер %d: завершает работу\n", id)
				return
			}
		}
	}
}

func processJob(
	workerID int,
	job int,
	stopCh <-chan struct{},
) bool {
	done := make(chan struct{})

	// Имитируем обработку задания.
	go func() {
		time.Sleep(500 * time.Millisecond)
		close(done)
	}()

	timer := time.NewTimer(myTimeout)
	defer timer.Stop()

	select {
	case <-done:
		fmt.Printf("Воркер %d: задание %d выполнено\n", workerID, job)
		return true

	case <-timer.C:
		fmt.Printf("Воркер %d: задание %d — таймаут\n", workerID, job)
		return true

	case <-stopCh:
		fmt.Printf("Воркер %d: остановка во время задания %d\n", workerID, job)
		return false
	}
}

func context_main_task() {
	jobs := make(chan int)
	stopCh := make(chan struct{})

	var wg sync.WaitGroup

	// Запускаем двух воркеров.
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go myWorker(i, jobs, stopCh, &wg)
	}

	// Отправляем задания.
	go func() {
		for i := 1; i <= 10; i++ {
			select {
			case <-stopCh:
				return
			case jobs <- i:
			}
		}
	}()

	// Через 2 секунды останавливаем воркеры.
	time.Sleep(2 * time.Second)
	close(stopCh)

	// Ждём завершения всех воркеров.
	wg.Wait()

	close(jobs)
	fmt.Println("Программа завершена")
}
