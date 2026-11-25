// 1) Написать мок сервис , ручки которого отвечают от 500-800ms, и с вероятностью 0.05 возвращают ошибку
// 1.1) Написать клиента , который дергает ручки учебного сервера
// 2) Написать функционал , 3 горутины , каждая из которых дергает свою ручку и отправляет данные в общий канал
// 3) Написать функционал , горутина , которая читает данный канал
// и результаты объединяет в 1 структуру и кладет данную структуру в общий канал
// 4) Добавить канал по логированию ошибок в горутинах , если хотя бы в одной горутине есть ошибка,
// то собранную структуру считаем невалижной и пропускаем, а ошибка по каждой горутине попадает в канал с ошибками
// 5) Добавить таймаут общий и таймаут для каждой горутины, которая обрабатывает запрос
// 6) Добавить graceful shutdown , программы , новые запросы не обрабатываются, текущие — либо успевают за таймаут, либо возвращают ошибку.

package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"sync"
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

type Timeouts struct {
	Profile time.Duration
	Orders  time.Duration
	Recs    time.Duration
}

// -------------------------------------------------------------------------------------------------------------------------------------------
// Тестовый сервис с ручками

type ExternalService struct {
	timeouts  Timeouts
	errorProb float64
}

func InitExternalService() *ExternalService {
	instance := &ExternalService{
		timeouts: Timeouts{
			Profile: 50 * time.Millisecond,
			Orders:  100 * time.Millisecond,
			Recs:    500 * time.Millisecond,
		},
		errorProb: 0.05,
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

func (es *ExternalService) getProfileData(w http.ResponseWriter, request *http.Request) {
	time.Sleep(es.timeouts.Profile)
	if es.isError() {
		http.Error(w, "mock service error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, `{"id":1,"email":"alice@mail.com"}`)
}

func (es *ExternalService) getOrdersData(w http.ResponseWriter, request *http.Request) {
	time.Sleep(es.timeouts.Orders)
	if es.isError() {
		http.Error(w, "mock service error", http.StatusInternalServerError)
		return
	}
	fmt.Fprintln(w, `{"orders": [{"id": 1, "number": 2}, {"id": 2, "number": 10}]}`)
}

func (es *ExternalService) getRecomendationsData(w http.ResponseWriter, request *http.Request) {
	time.Sleep(es.timeouts.Recs)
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

func (esc *ExternalServiceClient) getJSON(path string, dst any) error {
	resp, err := esc.client.Get(esc.serverUrl + path)
	if err != nil {
		return fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: unexpected status %s", path, resp.Status)
	}
	decoder := json.NewDecoder(resp.Body)
	decodeErr := decoder.Decode(dst)
	if decodeErr != nil {
		return fmt.Errorf("decode JSON from %s: %w", path, decodeErr)
	}
	return nil
}

func (esc *ExternalServiceClient) getProfile(userId int) (ProfileData, error) {
	var profile ProfileData
	if err := esc.getJSON("/profile", &profile); err != nil {
		return ProfileData{}, err
	}
	fmt.Printf("Got Profile for user %d", userId)
	return profile, nil
}

func (esc *ExternalServiceClient) getOrder(userId int) (OrderInfo, error) {
	var orderInfo OrderInfo
	if err := esc.getJSON("/orders", &orderInfo); err != nil {
		return OrderInfo{}, err
	}
	fmt.Printf("Got orders for user %d", userId)
	return orderInfo, nil
}

func (esc *ExternalServiceClient) getRecs(userId int) (RescInfo, error) {
	var rescInfo RescInfo
	if err := esc.getJSON("/recommendations", &rescInfo); err != nil {
		return RescInfo{}, err

	}
	fmt.Printf("Got reccomendations for user %d", userId)
	return rescInfo, nil
}

func InitExternalServiceClient(serviceUrl string, clientTimeOut time.Duration) *ExternalServiceClient {
	return &ExternalServiceClient{serverUrl: serviceUrl,
		client: &http.Client{Timeout: clientTimeOut},
	}
}

// -------------------------------------------------------------------------------------------------------------------------------------------

func getUserInfoWorker(client *ExternalServiceClient, userID int, wg *sync.WaitGroup, aggResultChan chan<- *UserData) {
	defer wg.Done()

	resultChan := make(chan any, 3)
	var innerWG sync.WaitGroup

	innerWG.Add(1)
	// получаем профиль пользователя
	go func(resultChan chan<- any, userId int, wg *sync.WaitGroup) {
		defer wg.Done()
		data, err := client.getProfile(userID)
		if err != nil {
			fmt.Println("error")
		}
		resultChan <- data
	}(resultChan, userID, &innerWG)

	// получаем заказы пользователя
	innerWG.Add(1)
	go func(resultChan chan<- any, userId int, wg *sync.WaitGroup) {
		defer wg.Done()
		data, err := client.getOrder(userId)
		if err != nil {
			fmt.Println("error")
		}
		resultChan <- data
	}(resultChan, userID, &innerWG)

	innerWG.Add(1)
	go func(resultChan chan<- any, userId int, wg *sync.WaitGroup) {
		defer wg.Done()
		data, err := client.getRecs(userId)
		if err != nil {
			fmt.Println("error")
		}
		resultChan <- data
	}(resultChan, userID, &innerWG)

	// получаем рекомендации пользователя

	go func() {
		aggUserData := &UserData{}
		for range 3 {
			result := <-resultChan
			switch value := result.(type) {
			case ProfileData:
				aggUserData.ID = value.ID
				aggUserData.Email = value.Email
			case OrderInfo:
				aggUserData.Orders = value.Orders
			case RescInfo:
				aggUserData.Recs = value.Recs
			case nil:
				fmt.Println("Ошибка в ручке")
			default:
				fmt.Printf("Неожиданный тип результата: %T\n", value)
			}
		}
		aggResultChan <- aggUserData
	}()

	go func() {
		innerWG.Wait()
	}()

	// ждем, когда выполнятся все горутины

}

func mini_aggragator_main() {

	testServerClass := InitExternalService()
	externalServer := runTestService(testServerClass)
	aggResults := make(chan *UserData, 20)
	defer externalServer.Close()

	numbers := [16]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

	client := InitExternalServiceClient(externalServer.URL, 1*time.Second)

	var generalWG sync.WaitGroup

	for _, userID := range numbers {

		generalWG.Add(1)
		go getUserInfoWorker(client, userID, &generalWG, aggResults)
	}

}
