package main
//=============================================================================================================================
	// Дан сервер, доступный по адресу localhost:8082. По запросу localhost:8082/mark?name=<имя студента> сервер возвращает:

	// код 200 и значение оценки студента, если всё прошло успешно
	// код 404, если студент не найден
	// код 500, если у сервера проблема
	// Создайте функцию BestStudents(names []string) (string, error),
	// которая выводит список студентов с оценками выше средней успеваемости из списка names в алфавитном порядке через запятую.
	// Функция возвращает ошибку, если невозможно получить оценку хотя бы одного студента.
//=============================================================================================================================

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func BestStudents(names []string) (string, error) {
	baseUrl := "http://localhost:8082/mark"

	studentMap := make(map[string]int)

	u, err := url.Parse(baseUrl)
	if err != nil {
		return "", err
	}

	client := &http.Client{}

	for _, name := range names {
		uCopy := *u

		q := uCopy.Query()
		q.Set("name", name)
		uCopy.RawQuery = q.Encode()

		req, err := http.NewRequest(http.MethodGet, uCopy.String(), nil)
		if err != nil {
			return "", err
		}

		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}

		switch resp.StatusCode {
		case 404:
			resp.Body.Close()
			return "", errors.New("student not found: " + name)

		case 500:
			resp.Body.Close()
			return "", errors.New("server error")

		case 200:
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				return "", err
			}

			mark, err := strconv.Atoi(string(body))
			if err != nil {
				return "", err
			}

			studentMap[name] = mark

		default:
			resp.Body.Close()
			return "", errors.New("unexpected error")
		}
	}

	if len(studentMap) == 0 {
		return "", errors.New("no valid marks")
	}

	sum := 0
	for _, v := range studentMap {
		sum += v
	}

	avg := sum / len(studentMap)

	ans := make([]string, 0)
	for k, v := range studentMap {
		if v > avg {
			ans = append(ans, k)
		}
	}

	stringAns := strings.Join(ans, ",")
	return stringAns, nil
}