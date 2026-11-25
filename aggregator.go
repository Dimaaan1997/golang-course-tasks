package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"
)

// Структура для хранения агрегированных данных
type UserProfile struct {
	ID          int
	ProfileData string
	OrdersData  string
	RecsData    string
}

// startMockServer запускает локальный тестовый HTTP-сервер с тремя эндпоинтами.
// /profile и /orders отвечают быстро, /recommendations — медленно (600ms):
// он не уложится в таймаут запроса (400ms) и вернет ошибку context deadline exceeded.
func startMockServer() *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		fmt.Fprintln(w, `{"id":1,"name":"Alice"}`)
	})

	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		fmt.Fprintln(w, `{"orders":[1,2,3]}`)
	})

	// Этот эндпоинт намеренно медленный — он не уложится в таймаут
	mux.HandleFunc("/recommendations", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(600 * time.Millisecond)
		fmt.Fprintln(w, `{"recs":["item_a","item_b"]}`)
	})

	return httptest.NewServer(mux)
}

// fetchService - это воркер, который делает один запрос
func fetchService(ctx context.Context, client *http.Client, url string, dataCh chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	// Создаем под-запрос с таймаутом, чтобы не ждать вечно
	// Советую попробовать поставить разные временные значения и понаблюдать что будет происходить)
	reqCtx, cancel := context.WithTimeout(ctx, 400*time.Millisecond)
	defer cancel()

	req, _ := http.NewRequestWithContext(reqCtx, "GET", url, nil)
	resp, err := client.Do(req)

	if err != nil {
		// Если не удалось, отправляем ошибку
		dataCh <- fmt.Sprintf("error fetching %s: %v", url, err)
		return
	}
	defer resp.Body.Close()
	dataCh <- fmt.Sprintf("success from %s (status: %d)", url, resp.StatusCode)
}

func agregator_main() {
	// Запускаем локальный mock-сервер вместо реальных внешних URL
	server := startMockServer()
	defer server.Close()

	client := &http.Client{Timeout: 1 * time.Second}
	services := []string{
		server.URL + "/profile",         // ответит быстро (~50ms)
		server.URL + "/orders",          // ответит быстро (~100ms)
		server.URL + "/recommendations", // намеренно медленный (~600ms) — упрется в таймаут 400ms
	}

	// 1. Создаем контекст с общим таймаутом для всей операции
	// Советую попробовать поставить разные временные значения и понаблюдать что будет происходить)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	// 2. Fan-out: Запускаем горутины для каждого сервиса
	var wg sync.WaitGroup
	dataCh := make(chan string, len(services)) // Буферизованный канал для результатов

	for _, url := range services {
		wg.Add(1)
		go fetchService(ctx, client, url, dataCh, &wg)
	}

	// 3. Запускаем отдельную горутину, которая закроет канал, когда все воркеры закончат
	go func() {
		wg.Wait()
		close(dataCh)
	}()

	// 4. Fan-in: Собираем результаты
	var profile UserProfile
	_ = profile // в реальном коде здесь был бы парсинг JSON и заполнение структуры
	for result := range dataCh {
		fmt.Println("Получен результат:", result)
	}

	fmt.Println("\nОперация завершена. Общий дедлайн не понадобился, ctx.Err():", ctx.Err())
}
