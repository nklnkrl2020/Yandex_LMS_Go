package main

//=============================================================================================================================
	// Напишите веб-сервер, который будет считать метрики времени ответа сервиса.
	// Возьмите в качестве основы предыдущий веб-сервер из предыдущего задания
	// и добавьте к нему хендлер /metrics — он будет возвращать число запросов, которые сделаны за числом Фибоначчи:
//=============================================================================================================================

import (
	"fmt"
	"net/http"
	"sync"
)

type MyHandler struct{
	mu       sync.Mutex
    requests int
}

var a,b int = 1,1

func (h *MyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, a)
	a,b = b, a+b
}

func ( h *MyHandler ) Metrics(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.requests++
}

func main() {
	handler := &MyHandler{}
	
	http.HandleFunc("/metrics", handler.Metrics)
	http.ListenAndServe(":8080", handler)
}