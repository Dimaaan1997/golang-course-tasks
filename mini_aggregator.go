// Добавить контекст с таймаутом для 3 методов получения данных
// До

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"
)

type ProfileData struct {
	ID    int    `json:"id" `
	Email string `json:"email"`
}

type Order struct {
	ID     int `json:"id"`
	Number int `json:"number"`
}

type RescInfo struct {
	Recs []int `json:"recs"`
}

type OrderInfo struct {
	Orders []Order `json:"orders"`
}

type UserData struct {
	ID     int
	Email  string
	Orders []Order
	Recs   []int
}

func randomInt(min, max int) int {
	return rand.Intn(max-min+1) + min
}

// -------------------------------------------------------------------------------------------------------------------------------------------
// Тестовый сервис с ручками

type ExternalService struct {
	workerTimeMin int64
	workTimeMax   int64
	errorProb     float64
}

func InitExternalService() *ExternalService {
	instance := &ExternalService{
		workerTimeMin: 500,
		workTimeMax:   800,
		errorProb:     0.05,
	}
	return instance
}

func (es *ExternalService) isError() bool {
	if rand.Float64() < es.errorProb {
		return true
	} else {
		return false
	}
}

func (es *ExternalService) getWorkTime() time.Duration {
	// seconds := randv2.IntN(int(es.workTimeMax)) + int(es.workerTimeMin)
	seconds := randomInt(int(es.workerTimeMin), int(es.workTimeMax))
	return time.Millisecond * time.Duration(seconds)
}

func (es *ExternalService) getProfileData(w http.ResponseWriter, request *http.Request) {
	time.Sleep(es.getWorkTime())
	if es.isError() {
		http.Error(w, "mock service error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, `{"id":1,"email":"alice@mail.com"}`)
}

func (es *ExternalService) getOrdersData(w http.ResponseWriter, request *http.Request) {
	time.Sleep(es.getWorkTime())
	if es.isError() {
		http.Error(w, "mock service error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, `{"orders": [{"id": 1, "number": 2}, {"id": 2, "number": 10}]}`)
}

func (es *ExternalService) getRecomendationsData(w http.ResponseWriter, request *http.Request) {
	time.Sleep(es.getWorkTime())
	if es.isError() {
		http.Error(w, "mock service error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, `{"recs": [1, 2]}`)

}

// -------------------------------------------------------------------------------------------------------------------------------------------
// Запуск тестового сервера

var testServer *ExternalService = InitExternalService()

func runTestService(es *ExternalService) *httptest.Server {
	router := http.NewServeMux()
	router.HandleFunc("/profile", es.getProfileData)
	router.HandleFunc("/orders", es.getOrdersData)
	router.HandleFunc("/recommendations", es.getRecomendationsData)
	return httptest.NewServer(router)
}

// -------------------------------------------------------------------------------------------------------------------------------------------
// Клиент тестового сервера
type ExternalServiceClient struct {
	serverUrl string
	client    *http.Client
}

func (esc *ExternalServiceClient) getJSON(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		esc.serverUrl+path,
		nil,
	)
	if err != nil {
		return fmt.Errorf("Create request error: %w\n", err)
	}

	resp, err := esc.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request error: %w\n", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: unexpected status error %s\n", path, resp.Status)
	}
	decoder := json.NewDecoder(resp.Body)
	decodeErr := decoder.Decode(dst)
	if decodeErr != nil {
		return fmt.Errorf("decode JSON from %s error: %w\n", path, decodeErr)
	}
	return nil
}

func (esc *ExternalServiceClient) getProfile(ctx context.Context, userId int) (ProfileData, error) {
	var profile ProfileData
	if err := esc.getJSON(ctx, "/profile", &profile); err != nil {
		return ProfileData{}, err
	}
	fmt.Printf("Got Profile for user %d\n", userId)
	return profile, nil
}

func (esc *ExternalServiceClient) getOrder(ctx context.Context, userId int) (OrderInfo, error) {
	var orderInfo OrderInfo
	if err := esc.getJSON(ctx, "/orders", &orderInfo); err != nil {
		return OrderInfo{}, err
	}
	fmt.Printf("Got orders for user %d\n", userId)
	return orderInfo, nil
}

func (esc *ExternalServiceClient) getRecs(ctx context.Context, userId int) (RescInfo, error) {
	var rescInfo RescInfo
	if err := esc.getJSON(ctx, "/recommendations", &rescInfo); err != nil {
		return RescInfo{}, err

	}
	fmt.Printf("Got reccomendations for user %d\n", userId)
	return rescInfo, nil
}

func NewExternalServiceClient(serviceUrl string, clientTimeOut time.Duration) *ExternalServiceClient {
	return &ExternalServiceClient{serverUrl: serviceUrl,
		client: &http.Client{Timeout: clientTimeOut},
	}
}

// Горутины
// -------------------------------------------------------------------------------------------------------------------------------------------

func getProfile(ctx context.Context, userData *UserData, client *ExternalServiceClient, workerError chan<- error, userId int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if recovered := recover(); recovered != nil {
			err := fmt.Errorf("profile service panic: %v\n", recovered)
			workerError <- err
		}
	}()

	data, err := client.getProfile(ctx, userId)
	if err != nil {
		workerError <- err
		return
	}
	userData.ID = data.ID
	userData.Email = data.Email
}

func getOrder(ctx context.Context, userData *UserData, client *ExternalServiceClient, workerError chan<- error, userId int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if recovered := recover(); recovered != nil {
			err := fmt.Errorf("order service panic: %v\n", recovered)
			workerError <- err
		}
	}()

	data, err := client.getOrder(ctx, userId)
	if err != nil {
		workerError <- err
		return
	}
	userData.Orders = data.Orders
}

func getRecs(ctx context.Context, userData *UserData, client *ExternalServiceClient, workerError chan<- error, userId int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if recovered := recover(); recovered != nil {
			err := fmt.Errorf("recomendations service panic: %v\n", recovered)
			workerError <- err
		}
	}()

	data, err := client.getRecs(ctx, userId)
	if err != nil {
		workerError <- err
		return
	}
	userData.Recs = data.Recs
}

// -------------------------------------------------------------------------------------------------------------------------------------------

func getUserInfoWorker(
	rootCtx context.Context,
	client *ExternalServiceClient,
	userID int, wg *sync.WaitGroup,
	aggResultChan chan<- *UserData,
	errorChan chan<- error) {

	// Начало функции
	defer wg.Done()

	var innerWG sync.WaitGroup
	aggUserData := &UserData{}
	workerError := make(chan error, 3)

	workerCtx, cancel := context.WithTimeout(rootCtx, time.Second*1)
	defer cancel()

	workersDone := make(chan struct{})

	innerWG.Add(1)
	// получаем профиль пользователя
	go getProfile(workerCtx, aggUserData, client, workerError, userID, &innerWG)
	// получаем заказы пользователя
	innerWG.Add(1)
	go getOrder(workerCtx, aggUserData, client, workerError, userID, &innerWG)
	// получаем рекомендации пользователя
	innerWG.Add(1)
	go getRecs(workerCtx, aggUserData, client, workerError, userID, &innerWG)

	// ждем, когда выполнятся все горутины, в случае ошибки , пересылаем локальные ошибки в общие ошибки
	go func() {
		innerWG.Wait()
		close(workerError)
		close(workersDone)
	}()

	select {
	case <-workerCtx.Done():
		if workerCtx.Err() == context.DeadlineExceeded {
			errorChan <- fmt.Errorf("General Timeout for workers %d\n", userID)
			<-workersDone
			return
		}
		<-workersDone
	case <-workersDone:
	}
	isError := false
	for err := range workerError {
		isError = true
		errorChan <- fmt.Errorf("user %d: %w\n", userID, err)
	}
	if isError {
		return
	}
	aggResultChan <- aggUserData
}

func mini_aggragator_main() {
	defer fmt.Printf("После очистки: %d\n", runtime.NumGoroutine())

	testServerClass := InitExternalService()
	externalServer := runTestService(testServerClass)
	aggResults := make(chan *UserData, 20)
	errorChan := make(chan error, 10)
	defer externalServer.Close()

	// rootCtx, cancel := context.WithCancel(context.Background())
	rootCtx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGTERM,
		os.Interrupt,
	)
	defer stop()

	numbers := [16]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	client := NewExternalServiceClient(externalServer.URL, 1*time.Second)
	var generalWG sync.WaitGroup

loop:
	for _, userID := range numbers {
		select {
		case <-rootCtx.Done():
			break loop
		default:
			generalWG.Add(1)
			go getUserInfoWorker(rootCtx, client, userID, &generalWG, aggResults, errorChan)
		}
	}

	go func() {
		generalWG.Wait()
		close(aggResults)
		close(errorChan)
	}()

	var printWG sync.WaitGroup

	printWG.Add(1)
	go func(wg *sync.WaitGroup, aggResult <-chan *UserData) {
		defer wg.Done()
	loop:
		for data := range aggResult {
			select {
			case <-rootCtx.Done():
				break loop
			default:
				fmt.Printf("%+v\n", data)
				time.Sleep(5 * time.Second)
			}
		}
	}(&printWG, aggResults)

	printWG.Add(1)
	go func(wg *sync.WaitGroup, errorChan <-chan error) {
		defer wg.Done()
	loop:
		for err := range errorChan {
			select {
			case <-rootCtx.Done():
				break loop
			default:
				fmt.Printf("%+v\n", err)
				time.Sleep(5 * time.Second)
			}
		}
	}(&printWG, errorChan)

	printWG.Wait()

}
