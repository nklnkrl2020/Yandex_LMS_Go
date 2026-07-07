package main

//=============================================================================================================================
	// Реализуйте HTTP-сервер на Go, который:

	// При запросе по адресу / возвращает следующее число Фибоначчи (0, 1, 1, 2, 3, ...).
	// При запросе по адресу /metrics возвращает строку вида rpc_duration_milliseconds_count N, где N — число запросов к хендлеру /.
	// Требования:

	// Подсчёт числа запросов реализовать через middleware Metrics(next http.HandlerFunc).
	// Middleware Metrics должен увеличивать метрику только для обработчика /, но не для /metrics.
	// Используйте мьютекс для синхронизации доступа к переменным состояния.
	// Число запросов не должно увеличиваться при обращении к /metrics.
//=============================================================================================================================

import (
	"fmt"
	"net/http"
	"sync"
)

type Counter struct{
	N int
	mutex sync.Mutex
}

var a,b int = 0,1

var count Counter

func Metrics(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func (w http.ResponseWriter, r *http.Request)  {
		
		count.mutex.Lock()
		fmt.Fprintf(w, "rpc_duration_milliseconds_count %d", count.N)
		count.mutex.Unlock()

		next.ServeHTTP(w, r)
	})

}

func homeHandle(w http.ResponseWriter, r *http.Request) {

	// Проверка на точный путь, так как "/" в стандартном mux работает как root-префикс
	if r.URL.Path != "/" {
		return
	}
	fmt.Fprintf(w, "%d", b)
	a , b = b, a+b
	count.mutex.Lock()
	count.N++
	count.mutex.Unlock()
}

func main() {
	mux := http.NewServeMux()

	// регистрация маршрута
	mux.HandleFunc("/", Metrics(homeHandle))
	mux.HandleFunc("/metrics", Metrics(homeHandle))

	http.ListenAndServe(":8000", mux)
}