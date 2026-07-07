package main
//=============================================================================================================================
	// Дан сервер, доступный по адресу localhost:8082. По запросу localhost:8082/mark?name=<имя студента> сервер возвращает:

	// код 200 и значение оценки студента, если всё прошло успешно
	// код 404, если студент не найден
	// код 500, если у сервера проблема
	// Напишите функцию Average(names []string) (int, error),
	// которая выводит среднюю успеваемость студентов с именами names.
	// Функция возвращает ошибку, если невозможно получить оценку хотя бы одного студента.
//=============================================================================================================================

import (
    "net/http"
    "net/url"
    "io"
    "errors"
    "strconv"
)

func Average(names []string) (int, error) {
	baseUrl := "http://localhost:8082/mark"

	u, err := url.Parse(baseUrl)
	if err != nil {
		return 0, err
	}

	client := &http.Client{}
	buf := make([]int, 0)

	for _, name := range names {
		uCopy := *u

		q := uCopy.Query()
		q.Set("name", name)
		uCopy.RawQuery = q.Encode()

		req, err := http.NewRequest(http.MethodGet, uCopy.String(), nil)
		if err != nil {
			return 0, err
		}

		resp, err := client.Do(req)
		if err != nil {
			return 0, err
		}
		defer resp.Body.Close()

		switch resp.StatusCode {
		case 404:
			return 0, errors.New("student not found: " + name)
		case 500:
			return 0, errors.New("server error")
		case 200:
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return 0, err
			}

			mark, err := strconv.Atoi(string(body))
			if err != nil {
				return 0, err
			}

			buf = append(buf, mark)
		default:
			return 0, errors.New("unexpected error")
		}
	}

	if len(buf) == 0 {
		return 0, errors.New("no valid marks")
	}

	sum := 0
	for _, v := range buf {
		sum += v
	}

	return sum / len(buf), nil
}