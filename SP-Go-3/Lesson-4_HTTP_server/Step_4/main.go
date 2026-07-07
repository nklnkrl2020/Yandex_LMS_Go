package main

//=============================================================================================================================
	// Реализуйте HTTP-сервер с помощью http.HandleFunc,
	// который по запросу на адрес /echo возвращает значение параметра msg из строки запроса.
	// Если параметр msg отсутствует или пустой — вернуть текст "empty".
//=============================================================================================================================

import (
	"fmt"
	"net/http"
)

func echoHandler(w http.ResponseWriter, r *http.Request) {
	msg := r.URL.Query().Get("msg")
	if msg == "" {
		fmt.Fprintf(w,"empty")
		return
	}
	fmt.Fprintf(w, "%s", msg)
}

func main() {

	http.HandleFunc("/echo", echoHandler)

	http.ListenAndServe(":8080", nil)
}