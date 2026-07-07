package main
//=============================================================================================================================
	// Напишите функцию StartServer(maxTimeout time.duration), которая запускает веб-сервер по адресу http://localhost:8080.
	// При обращении по URL http://localhost:8080/readSource сервер должен сделать запрос по другому адресу:
	// http://localhost:8081/provideData (код запуска сервера localhost:8081 писать не нужно) и вернуть полученные данные.
	// Используйте http.timeoutHandler, чтобы ограничить время ожидания данных с сервера localhost:8081.
	// При превышении лимита maxTimeout пользователю должна вернуться ошибка с кодом StatusServiceUnavailable,
	// иначе — полученные данные.
//=============================================================================================================================

import (
    "context"
    "io"
    "net/http"
    "time"
)

func StartServer(maxTimeout time.Duration) {
    mux := http.NewServeMux()

    // Основной обработчик
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ctx, cancel := context.WithTimeout(r.Context(), maxTimeout)
        defer cancel()

        // Запрос на другой сервер
        req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8081/provideData", nil)
        if err != nil {
            http.Error(w, err.Error(), http.StatusServiceUnavailable)
            return
        }

        client := &http.Client{}
        resp, err := client.Do(req)

        // Проверка на таймаут
        if ctx.Err() == context.DeadlineExceeded {
            http.Error(w, "timeout exceeded", http.StatusServiceUnavailable)
            return
        }

        // Ошибка в клиентском запросе
        if err != nil {
            http.Error(w, err.Error(), http.StatusServiceUnavailable)
            return
        }
        defer resp.Body.Close()

        // Читаем тело
        body, err := io.ReadAll(resp.Body)
        if err != nil {
            http.Error(w, err.Error(), http.StatusServiceUnavailable)
            return
        }

        // Возвращаем данные клиенту
        w.WriteHeader(http.StatusOK)
        w.Write(body)
    })

    // Оборачиваем в TimeoutHandler
    wrapped := http.TimeoutHandler(handler, maxTimeout, "server timeout\n")

    mux.Handle("/readSource", wrapped)

    server := &http.Server{
        Addr:    ":8080",
        Handler: mux,
    }

    // Запуск сервера
    server.ListenAndServe()
}

