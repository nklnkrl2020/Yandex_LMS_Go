package main

//=============================================================================================================================
	// Реализуйте HTTP-сервер на Go, который:

	// Обрабатывает запросы по пути /hello и возвращает строку Hello, middleware!.
	// Использует middleware-функцию Logger(next http.Handler) http.Handler,
	// которая логирует сообщение incoming request,
	// HTTP-метод и путь каждого запроса через пакет slog перед передачей управления следующему обработчику.
//=============================================================================================================================

import (
	"fmt"
	"net/http"
	"log/slog"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		    // Логируем информацию о запросе
			slog.Info(
				"incoming request",
				"method",  r.Method,
				"path", r.URL.Path,
			)

			// Передаём управление следующему обработчику
			next.ServeHTTP(w, r)
	})
}

// handler
func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, middleware!")
}

func main() {
	mux := http.NewServeMux()

	// регистрация маршрута
	mux.HandleFunc("/hello", helloHandler)

	handler := Logger(mux)

	http.ListenAndServe(":8000", handler)
}