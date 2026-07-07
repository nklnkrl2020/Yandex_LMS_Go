package main

//=============================================================================================================================
// Реализуйте функцию
// ParseHTTPStatus(statusLine string) (code int, reason string)
// которая принимает строку статуса HTTP-ответа (например, "HTTP/1.1 404 Not Found")
// и возвращает числовой код статуса и текстовое пояснение (reason phrase).

// Гарантируется, что на вход всегда подается строка вида:
// "HTTP/<версия> <код> <reason phrase>"
// Код всегда трехзначный, reason phrase может содержать пробелы.
//=============================================================================================================================

import (
	"strconv"
	"strings"
)

func ParseHTTPStatus(statusLine string) (code int, reason string) {
	splitString := strings.Split(statusLine, " ")

	code,err := strconv.Atoi(splitString[1])
	if err != nil {
		return 
	}
	
	for i:=2; i < len(splitString); i++ {
		reason += splitString[i] + " "
	}

	reason,_ = strings.CutSuffix(reason, " ")

	return code, reason
}