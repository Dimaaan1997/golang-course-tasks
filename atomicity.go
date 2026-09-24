// Атомарность

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// НЕПРАВИЛЬНО
func raceCounter() {
	var counter int
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++
		}()
	}
	wg.Wait()
	fmt.Println("Race Counter:", counter) // Непредсказуемый результат
}

// ПРАВИЛЬНО, но медленнее. Решение через sync.Mutex
func mutexCounter() {
	var counter int
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("Mutex Counter:", counter) // Всегда 1000
}

// ПРАВИЛЬНО и БЫСТРО через Atomic
func atomicCounter() {
	// Важно: используем int64, так как atomic.AddInt64 требует int64
	var counter int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Атомарно увеличиваем счетчик на 1
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()

	// Здесь, ПОСЛЕ wg.Wait(), можно читать counter и напрямую:
	// Wait гарантирует, что все записи горутин уже видны.
	// Но если читать счетчик, ПОКА горутины еще пишут (например, для
	// прогресс-бара), обязателен atomic.LoadInt64 — смешивать атомарные
	// записи с обычными чтениями нельзя, это гонка данных.
	finalValue := atomic.LoadInt64(&counter)
	fmt.Println("Atomic Counter:", finalValue) // Всегда 1000
}
