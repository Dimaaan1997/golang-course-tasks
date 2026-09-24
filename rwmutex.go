// Задача на кэширование

package main

import (
	"fmt"
	"sync"
	"time"
)

// SafeCache - это потокобезопасный кэш
type SafeCache struct {
	mu    sync.RWMutex
	items map[string]string
}

func NewSafeCache() *SafeCache {
	return &SafeCache{
		items: make(map[string]string),
	}
}

// Get - операция чтения
func (c *SafeCache) Get(key string) (string, bool) {
	// Блокируем на чтение. Другие горутины тоже могут вызывать Get() одновременно.
	c.mu.RLock()
	defer c.mu.RUnlock()

	value, ok := c.items[key]
	return value, ok
}

// Set - операция записи
func (c *SafeCache) Set(key, value string) {
	// Блокируем на запись. Ни одна другая горутина не может ни читать, ни писать.
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = value
}

func mutex_main() {
	cache := NewSafeCache()
	var wg sync.WaitGroup

	// Каждый читатель читает дважды: до записи и после
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// Первая волна чтений — писатель еще не успел
			if val, ok := cache.Get("key"); ok {
				fmt.Printf("Читатель #%d (до записи): %s\n", id, val)
			} else {
				fmt.Printf("Читатель #%d (до записи): ключ не найден\n", id)
			}
			time.Sleep(200 * time.Millisecond)
			// Вторая волна — писатель уже записал
			if val, ok := cache.Get("key"); ok {
				fmt.Printf("Читатель #%d (после записи): %s\n", id, val)
			} else {
				fmt.Printf("Читатель #%d (после записи): ключ не найден\n", id)
			}
		}(i)
	}

	// Запускаем одного "писателя"
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(100 * time.Millisecond) // первая волна чтений уже прошла
		fmt.Println("Писатель: устанавливаю значение...")
		cache.Set("key", "hello from writer")
		fmt.Println("Писатель: значение установлено.")
	}()

	wg.Wait()
}
