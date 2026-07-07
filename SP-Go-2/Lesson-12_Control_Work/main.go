package main

//=============================================================================================================================
// Все сообщения — это один большой текст. Каждое новое сообщение — на новой строке.

// Напишите функцию:

// type Ticket struct {
//     Ticket string
//     User   string
//     Status string
//     Date   time.Time
// }

// func GetTasks(text string, user *string, status *string) []Ticket
// чтобы найти все задачи указанного пользователя и статуса. Если передать nil вместо пользователя или статуса, задачи по этим полям не будут фильтроваться.

// Примеры Входная строка

// TICKET-12345_Паша Попов_Готово_2024-01-01
// Структура данных

// timeStamp, _ := time.Parse("2006-01-02", "2024-01-01")
// ticket := Ticket{
//     Ticket: "TICKET-12345",
//     User:   "Паша Попов",
//     Status: "Готово",
//     Date:   timeStamp,
// }
// Обработка ошибок Если строка не соответствует правилам - просто пропускайте эту строчку

// Входная строка 12345_Паша Попов_Готово_2024-01-01 ошибочная - не начинается с Ticket - пропускаем ее. Входная строка TICKET-12345_Паша Попов_Готово_самый лучший день ошибочная - самый лучший день не является датой.

//=============================================================================================================================
//=============================================================================================================================
// Перепишите функцию из вступительного задания следующим образом

// type Ticket struct {
//     Ticket string
//     User   string
//     Status string
//     Date   time.Time
// }

// func GetTasks(
//     ctx context.Context,
//     r io.Reader,
//     w io.Writer,
//     user *string,
//     status *string,
//     timeout time.Duration,
// ) error
// Раньше вы получали переменную text типа string в качестве входных данных, теперь данные будут передаваться в функцию через r io.Reader. Ответ будем писать в w io.Writer в формате json. Добавим возможность остановить выполнение функции прерыванием контекста ctx context.Context или по истечению таймаута timeout time.Duration. Текст ошибки можете определить на свое усмотрение.
//=============================================================================================================================

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"
	"time"
	"encoding/json"
)

	type Ticket struct {
	    Ticket string 	 `json:"Ticket"`
	    User   string 	 `json:"User"`
	    Status string 	 `json:"Status"`
	    Date   time.Time `json:"Date"`
	}


func GetTasks(ctx context.Context, r io.Reader, w io.Writer, user *string, status *string, timeout time.Duration) error {
		timer := time.NewTimer(timeout)
		defer timer.Stop()

		var result []Ticket

		validStatuses := map[string]bool{
			"Готово":           true,
			"В работе":         true,
			"Не будет сделано": true,
		}

		scan := bufio.NewScanner(r)
		
		for scan.Scan(){

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
				return errors.New("Timeout")

			default:
			}

			text := scan.Text()
			line := strings.TrimSpace(text)

			if line == "" {
				continue
			}
	
			parts := strings.Split(line, "_")
			if len(parts) != 4 {
				continue
			}
	
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
	
			if !strings.HasPrefix(parts[0], "TICKET-") {
				continue
			}
	
			if !validStatuses[parts[2]] {
				continue
			}
	
			date, err := time.Parse("2006-01-02", parts[3])
			if err != nil {
				continue
			}
	
			t := Ticket{
				Ticket: parts[0],
				User:   parts[1],
				Status: parts[2],
				Date:   date,
			}
	
			if (user == nil || t.User == *user) && (status == nil || t.Status == *status) {
				result = append(result, t)
			}

		}

		if err := scan.Err(); err != nil {
			return errors.New("scan error")
		}

		data, err := json.Marshal(result)
		if err != nil {
			return errors.New("marshal error")
		}
		_, err = w.Write(data)
		if err != nil {
			return errors.New("write error")
		}

		return nil

}