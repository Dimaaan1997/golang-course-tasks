package main

import (
	"fmt"
	"sync"
	"time"
)

// processTask имитирует долгую операцию (запрос в БД)
func processTask(taskID int, semaphore chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	// 1. Занимаем "слот" в семафоре.
	// Если все слоты заняты, эта строка заблокируется, пока один не освободится.
	semaphore <- struct{}{}
	defer func() { <-semaphore }() // 2. ОБЯЗАТЕЛЬНО освобождаем слот при выходе из функции

	fmt.Printf("Задача %d начала выполняться\n", taskID)
	time.Sleep(500 * time.Millisecond) // Имитируем работу с БД
	fmt.Printf("Задача %d завершилась\n", taskID)
}

func semaphore_main() {
	const maxConcurrency = 5 // Ограничим до 5 для наглядности
	const totalTasks = 20

	// Создаем семафор с емкостью 5
	semaphore := make(chan struct{}, maxConcurrency)
	var wg sync.WaitGroup

	fmt.Printf("Запускаем %d задач с ограничением параллелизма в %d\n", totalTasks, maxConcurrency)

	for i := 1; i <= totalTasks; i++ {
		wg.Add(1)
		go processTask(i, semaphore, &wg)
	}

	wg.Wait()
	fmt.Println("Все задачи выполнены.")
}
