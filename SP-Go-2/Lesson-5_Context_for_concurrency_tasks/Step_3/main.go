package main
//=============================================================================================================================
	// Напишите функцию
	// FetchAPI(ctx context.Context, urls []string, timeout time.Duration) []*APIResponse,
	// которая одновременно (concurrently) получает данные из переданных urls (метод GET).
	// Используйте контекст, чтобы ограничить время запроса и отмены ожидания свыше timeout.
	// В случае ошибки верните её в соответствующем объекте APIResponse.
	// При превышении таймаута ожидания должна быть ошибка context.DeadlineExceeded.
	// В коде должна быть структура:

	// type APIResponse struct { URL string // запрошенный URL Data string // тело ответа StatusCode int // код ответа Err error // ошибка, если возникла }
//=============================================================================================================================

import(
    "context"
    "net/http"
    "sync"
    "errors"
    "io"
    "time"
)

type APIResponse struct { 
    URL string 
    Data string 
    StatusCode int 
    Err error 
}

func FetchAPI(ctx context.Context, urls []string, timeout time.Duration) []*APIResponse {
    ctx, cancel := context.WithTimeout(ctx, timeout)
    defer cancel()

    client := &http.Client{}

    results := make([]*APIResponse, len(urls))
    var wg sync.WaitGroup
    wg.Add(len(urls))

    for i, url := range urls {
        i, url := i, url // локальная копия для горутины

        go func() {
            defer wg.Done()

            res := &APIResponse{URL: url}
            results[i] = res

            req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
            if err != nil {
                res.Err = err
                return
            }

            resp, err := client.Do(req)
            if err != nil {
                if errors.Is(ctx.Err(), context.DeadlineExceeded) {
                    res.Err = context.DeadlineExceeded
                } else {
                    res.Err = err
                }
                return
            }
            defer resp.Body.Close()

            body, err := io.ReadAll(resp.Body)
            if err != nil {
                res.Err = err
                return
            }

            res.Data = string(body)
            res.StatusCode = resp.StatusCode
        }()
    }

    wg.Wait()
    return results
}
