package main

//=============================================================================================================================
// Напишите веб-сервер, который будет возвращать приветствие с именем пользователя, полученным из параметра запроса.
// Если параметр пустой или отсутствует, сервер должен вернуть приветствие "hello stranger".
// Если в ответе не только английские буквы, приветствие должно гласить: "hello dirty hacker"
// (можете применить функцию из пакета strings или regexp.Match).
// Веб-сервер должен отвечать на порт :8080.
//=============================================================================================================================

import (
	"fmt"
	"net/http"
	"unicode"
)

type MyHandler struct{}

func (h *MyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		fmt.Fprintf(w, "hello stranger")
		return
	}
    for _,l := range name {
		if unicode.Is(unicode.Cyrillic, l) {
			fmt.Fprintf(w, "hello dirty hacker")
			return
		}
	}

	fmt.Fprintf(w, "hello %s", name)
}

func main() {
	handler := &MyHandler{}
	http.ListenAndServe(":8080", handler)
}