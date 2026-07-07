package main

//=============================================================================================================================
// Напишите программу, имитирующую портал викторин с несколькими вопросами и правильными ответами на них.
// Вопросы будут приходить один за другим. Время на ответ — 1 секунда.
// Если время истекло, переходите к следующему вопросу. В конце покажите количество правильных ответов.
// Если вы прислали ответ не в том регистре (например "GO" вместо "go") ответ все равно будет защитан.
// Сигнатура проверяемой функции:

// func QuizRunner(questions, answers []string, answerCh chan string) int
// questions — список вопросов answers — список ответов answerCh — канал с пользовательским вводом

// Результат — число правильных ответов.
//=============================================================================================================================

import (
	"strings"
	"time"
)

func QuizRunner(questions, answers []string, answerCh chan string) int {

	count := 0
	timeout := time.After(time.Second)
	for i := range answers{

		select {
		case res, ok := <-answerCh:
			if !ok {
				// канал закрыт 
				return count
			}
			res = strings.ToLower(res)
			res = strings.TrimSpace(res)
			ans := strings.ToLower(answers[i])
			ans = strings.TrimSpace(ans)
			if res == ans {
				count++
			}
			
		case <- timeout:
			continue
		}
		timeout = time.After(time.Second)
	}

	return count
}