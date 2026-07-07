package main

//=============================================================================================================================
// Реализуйте функции hasUpper и hasMinimumLength из прошлой задачи и добавьте к ним функцию hasLowerCase,
// которая проверяет наличие хотя бы одной строчной буквы, принимая на вход строку с паролем. 
// Напишите функцию ratePassword, которая использует для проверки функции hasUpper, hasLowerCase и hasMinimumLength 
// и, в зависимости от количества успешных проверок, возвращает строку Слабый пароль, Средний пароль или Сложный пароль 
// (одна, две или три успешные проверки соответственно). Если успешно не пройдена ни одна из проверок, нужно вернуть строку:
// Пароль недостаточно безопасен, придумайте новый.

// Все вспомогательные функции также возвращают true, если пароль соответствует условию, и false, если нет.
//=============================================================================================================================

import "unicode"
func ratePassword(s string)string{
    var count int
    if hasMinimumLength(s,8) {
        count++
    }
    if hasUpper(s){
        count++
    }
    if hasLowerCase(s){
        count++
    }
    switch count{
    case 1: return "Слабый пароль"
    case 2: return "Средний пароль"
    case 3: return "Сложный пароль"
    default: return "Пароль недостаточно безопасен, придумайте новый"
    }
}

func hasMinimumLength(s string,m int)bool{
    if len(s) >= m{
        return true
    }else{
        return false
    }
}

func hasUpper(s string)bool{
    tmp := []rune(s)
    for i:=range tmp{
        if unicode.IsUpper(tmp[i]){
            return true
        }
    }
    return false
}
func hasLowerCase(s string)bool{
    tmp := []rune(s)
    for i:=range tmp{
        if unicode.IsLower(tmp[i]){
            return true
        }
    }
    return false
}