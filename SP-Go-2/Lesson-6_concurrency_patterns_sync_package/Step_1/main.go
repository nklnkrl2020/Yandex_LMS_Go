package main
//=============================================================================================================================
	// Дан сервер, доступный по адресу localhost:8082. По запросу localhost:8082/mark?name=<имя студента> сервер возвращает:

	// код 200 и значение оценки студента, если всё прошло успешно
	// код 404, если студент не найден
	// код 500, если у сервера проблема
	// Напишите функцию Compare(name1, name2 string) (string, error),
	// которая сравнивает оценки двух студентов с именами name1 и name2 и выводит > (оценка студента 1 больше оценки студента 2),
	// < (оценка студента 1 меньше оценки студента 2) или = (оценка студента 1 равна оценке студента 2).
	// Функция возвращает ошибку, если невозможно получить оценку хотя бы одного студента.
//=============================================================================================================================

import (
    "net/http"
    "net/url"
    "io"
    "errors"
    "strconv"
)

func Compare(name1, name2 string) (string, error){
    mark1,err := getMark(name1)
    if err != nil {
        return "",err
    }
    mark2,err := getMark(name2)
    if err != nil{
        return "",err
    }
    switch {
    case mark1 > mark2 : return ">",nil
    case mark1 < mark2 : return "<",nil
    case mark1 == mark2 : return "=",nil
    default : return "",errors.New("any error")
    }
}

func getMark(name string) (int,error){
    req,err := http.NewRequest(http.MethodGet,"http://localhost:8082/mark?name=" + url.QueryEscape(name),nil)
    if err != nil{
        return 0,err
    }
    client := &http.Client{}
    resp,err := client.Do(req)
    if err != nil{
        return 0,err
    }
    defer resp.Body.Close()
    
    switch resp.StatusCode{
    case 404: return 404,errors.New("student not found " + name)
    case 500: return 500,errors.New("server error")
    case 200: ans,err := io.ReadAll(resp.Body)
            if err != nil {
                return 0,err
            }
            mark,err := strconv.Atoi(string(ans))
            if err != nil {
                return 0,err
            }
        return mark, nil
    default: return 0,errors.New("any error")
    }
}