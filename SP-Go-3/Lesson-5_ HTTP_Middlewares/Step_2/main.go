package main

//=============================================================================================================================
	// Реализуйте HTTP-сервер на Go, который:

	// Возвращает приветствие с именем пользователя, полученным из параметра name в строке запроса (/hello?name=John → hello John).
	// Если параметр name отсутствует или пустой, сервер должен вернуть приветствие "hello stranger".
	// Если параметр name содержит не только английские буквы (A-Z, a-z), сервер должен вернуть "hello dirty hacker".
	// Требования:

	// Валидация значения name на корректность (только буквы) должна происходить в middleware
	// Sanitize(next http.HandlerFunc)
	// Подстановка значения "stranger" при отсутствии или пустом параметре должна происходить в middleware
	// SetDefaultName(next http.HandlerFunc).
//=============================================================================================================================

import (
	"fmt"
	"net/http"
	"unicode"
)

func Sanitize(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func (w http.ResponseWriter, r *http.Request){
		name := r.URL.Query().Get("name")
		for _,ch := range name {
			if !unicode.IsLetter(ch) || ch > unicode.MaxASCII {
				fmt.Fprintf(w, "hello dirty hacker")
				return
			}
		}

		// Передаём управление следующему обработчику
			next.ServeHTTP(w, r)
	})
}

func SetDefaultName(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		q := r.URL.Query()
		
		if q.Get("name") == "" {
			q.Set("name", "stranger")
		}
	// обновляем query string
		r.URL.RawQuery = q.Encode()
	// Передаём управление следующему обработчику
		next.ServeHTTP(w, r)
	})

}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	
	name := r.URL.Query().Get("name")

	fmt.Fprintf(w,"hello %s", name)
}

func main() {

	handler := SetDefaultName(Sanitize(HelloHandler))


	http.HandleFunc("/hello", handler)
	http.ListenAndServe(":8080", handler)
}