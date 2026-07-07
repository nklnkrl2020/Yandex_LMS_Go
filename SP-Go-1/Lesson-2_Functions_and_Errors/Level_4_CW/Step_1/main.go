package main

//=============================================================================================================================
// Программист Арсений так увлекается кодингом на Go, что совсем не следит за временем. День от ночи он ещё более-менее отличает, когда изредка выглядывает в окно, но определять дату на глаз у него не получается.

// Помогите ему и напишите программу, которая поможет разработчику быстро сориентироваться во времени.

// Для этого реализуйте такие функции:

// currentDayOfTheWeek() string, которая возвращает текущий день недели (Понедельник, Вторник, Среда, Четверг, Пятница, Суббота, Воскресенье)
// dayOrNight() string, которая возвращает, День сейчас или Ночь. День для программы начинается в 10 утра, а заканчивается в 22 вечера включительно (Арсений, как и многие другие программисты, — сова)
// nextFriday() int, которая вычисляет, сколько дней до следующей пятницы, включая сегодняшний день (если сегодня пятница, то 0). Арсений с нетерпением ждёт выходных, чтобы наконец выбраться на улицу
// CheckCurrentDayOfTheWeek(answer string) bool, которая проверяет, знает ли Арсений, какой сейчас день недели. Она должна принимать строку с предположением Арсения и выводить true, если Арсений угадал, и false в ином случае. Регистр ввода учитывать не нужно: Понедельник, понедельник и ПОНЕДЕЛЬНИК должны возвращать true (если, конечно, сегодня действительно понедельник)
// CheckNowDayOrNight(answer string) (bool, error), которая проверяет, знает ли Арсений, день сейчас или ночь. Она должна принимать строку с предположением Арсения и выводить true или false. Регистр также учитывать не нужно. Если на вход подана строка длиной больше или меньше четырёх символов, нужно возвращать пустую строку и ошибку: исправь свой ответ, а лучше ложись поспать
// Чтобы получить текущее время, используйте функцию TimeNow(). Она вернёт время в формате time.Time. Саму функцию TimeNow реализовывать не нужно.

// Формат ввода
// Функции currentDayOfTheWeek() string, dayOrNight() string, nextFriday() int, CheckCurrentDayOfTheWeek(answer string) bool и СheckNowDayOrNight(answer string) (bool, error)

// Примечания
// Все ошибки нужно корректно обрабатывать и возвращать их или nil. В разработке вам поможет официальная документация. Для проверки длины строки используйте функцию utf8.RuneCountInString().

// Обратите внимание, что в условии нужно использовать именно функцию TimeNow(). Эта функция никак не связана с реальным временем ученика.
//=============================================================================================================================

import (
    "time"
    "errors"
    "unicode/utf8"
    "strings"
)

func TimeNow() time.Time {
	return time.Now()
}

func currentDayOfTheWeek() string{
    t := TimeNow()
    var d = [] string {
    "Воскресенье",
	"Понедельник",
	"Вторник",
	"Среда",
	"Четверг",
	"Пятница",
	"Суббота",
    }
    return d[int(t.Weekday())]
}

func dayOrNight() string{
    t := TimeNow()
    hour := t.Hour()
    if hour >= 10 && hour <= 22 {
        return "День"
    }else{
        return "Ночь"
    }
}

func nextFriday() int{
     t := TimeNow()
    fr := int(t.Weekday())
    switch fr {
    case 5 : return 0
    case 4 : return 1
    case 3 : return 2
    case 2 : return 3
    case 1 : return 4
    case 0 : return 5
    case 6 : return 6
    default : return -1
    }
}

func CheckCurrentDayOfTheWeek(answer string) bool{
	answer = strings.ToLower(answer)
    d := currentDayOfTheWeek()
    d = strings.ToLower(d)
    if answer == d{
        	return true
        }else{
            return false
        }
}

func CheckNowDayOrNight(answer string) (bool, error){
    if utf8.RuneCountInString(answer) != 4 {
        return false,errors.New("исправь свой ответ, а лучше ложись поспать")
    }
    answer = strings.ToLower(answer)
    d := dayOrNight()
    d = strings.ToLower(d)
    if d == answer {
        return true,nil
    }else {
        return false,nil
    }
}