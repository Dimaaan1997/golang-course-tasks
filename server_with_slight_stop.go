package main

import (
	"context"
	"log"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// worker имитирует фоновую задачу (например, обработку очереди)
func some_worker(ctx context.Context, id int, wg *sync.WaitGroup) {
	defer wg.Done()
	log.Printf("Воркер #%d запущен", id)

	for {
		select {
		case <-ctx.Done(): // Проверяем, не пришел ли сигнал отмены
			log.Printf("Воркер #%d получил сигнал остановки и завершает работу", id)
			return
		default:
			// Имитируем полезную работу
			log.Printf("Воркер #%d работает...", id)
			time.Sleep(1 * time.Second)
		}
	}
}

func stop_main() {
	log.Println("Сервис запускается...")

	// 1. Создаем контекст, который будет отменен по сигналу ОС
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop() // Освобождаем ресурсы при выходе

	var wg sync.WaitGroup

	// 2. Запускаем нескольких воркеров, передавая им контекст
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go some_worker(ctx, i, &wg)
	}

	// 3. Блокируем main до получения сигнала остановки
	<-ctx.Done()
	log.Println("Получен сигнал остановки (SIGINT/SIGTERM). Ожидаем завершения воркеров...")

	// 4. Устанавливаем таймаут для graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Используем канал, чтобы дождаться, либо завершения воркеров, либо таймаута
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Все воркеры завершили работу. Сервис останавливается.")
	case <-shutdownCtx.Done():
		log.Println("Таймаут graceful shutdown завершен. Принудительная остановка.")
	}
}
