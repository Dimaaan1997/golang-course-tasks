package main

import (
	"fmt"
	"sync"
	"time"
)

func say(text string, wg *sync.WaitGroup) {

	// Выполняем Done , всегда после выполнения функции
	defer wg.Done()

	for i := 0; i < 5; i++ {
		fmt.Println(text)
	}
	// Добавили небольшую задержку
	time.Sleep(100 * time.Millisecond)
}

func main() {
	// // создаем список задач внутри главной горутины Go
	// var wg sync.WaitGroup
	// wg.Add(3)
	// go say("hello", &wg)
	// go say("hello", &wg)
	// fmt.Println("Менежер ждет, когда все задачи будут выполнены")
	// wg.Wait()
	// fmt.Println("Две задачи завершили свое выполнение")

	// var counter int
	// var wg sync.WaitGroup
	// // wg.Add(100)

	// for i := 0; i < 100; i++ {
	// 	 wg.Add(1)
	// 	go func() {
	// 		defer wg.Done()
	// 		for j := 0; j < 100; j++ {
	// 			counter++
	// 		}
	// 	}()
	// }
	// wg.Wait()
	// fmt.Println("Итоговое значение счетчика:", counter)
	// fmt.Println("Ожидаемое значение: 10000")
	// mutex_main()

	// var iterNumber int
	// iterNumber = 10000
	// start := time.Now()
	// // calculate_counter_wrong(iterNumber)
	// calculate_counter_mutex(iterNumber)
	// // calculate_counter_atomicy(iterNumber)
	// elapsed := time.Since(start)
	// fmt.Println(elapsed)

	// channels_main()

	// fanInmMain()
	// select_main()
	// context_main()
	// context_main_task()
	mini_aggragator_main()

}
