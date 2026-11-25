package main

import (
	"fmt"
	"sync"
)

// Функция-воркер, которая просто отправляет числа в свой канал
func workerFanIn(id int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(out) // Важно закрыть свой выходной канал, когда работа закончена
	for i := 0; i < 3; i++ {
		out <- id*10 + i // Воркер 1: 10, 11, 12. Воркер 2: 20, 21, 22.
	}
}

// Функция, реализующая fan-in
func fanIn(inputChannels ...<-chan int) <-chan int {
	var wg sync.WaitGroup

	// Создаем общий выходной канал
	output := make(chan int)

	// Внутренняя функция для чтения из одного канала и отправки в общий
	outputFunc := func(ch <-chan int) {
		defer wg.Done()
		for n := range ch {
			output <- n
		}
	}

	// Запускаем по горутине для каждого входного канала
	wg.Add(len(inputChannels))
	for _, ch := range inputChannels {
		go outputFunc(ch)
	}

	// Отдельная горутина, которая ждет, пока все читающие горутины завершатся,
	// и затем закрывает общий выходной канал.
	go func() {
		wg.Wait()
		close(output)
	}()

	return output
}

func fanInmMain() {
	// 1. Fan-out: Запускаем двух воркеров
	ch1 := make(chan int)
	ch2 := make(chan int)
	var wg sync.WaitGroup
	wg.Add(2)
	go workerFanIn(1, ch1, &wg)
	go workerFanIn(2, ch2, &wg)

	// 2. Fan-in: Собираем результаты из обоих каналов в один
	combinedOutput := fanIn(ch1, ch2)

	// 3. Читаем из общего канала, пока он не закроется
	for n := range combinedOutput {
		fmt.Println("Получено:", n)
	}

	// Ждем, пока воркеры не закроют свои каналы (хотя fan-in уже с этим справился)
	wg.Wait()
	fmt.Println("Работа завершена.")
}
