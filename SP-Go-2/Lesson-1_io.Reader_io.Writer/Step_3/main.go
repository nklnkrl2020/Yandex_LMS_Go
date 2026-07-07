package main
//=============================================================================================================================
	// Создайте структуру UpperWriter с полем UpperString string

	// type UpperWriter struct {
	//     UpperString string
	// }

	// и реализуйте интерфейс io.Writer.
	// Метод Write должен переводить строку в верхний регистр и записывать данные в поле UpperString.
	// Если возникает ошибка, функция должна возвращать её.
//=============================================================================================================================

import (
	// "errors"
	// "io"
	"strings"
)

type UpperWriter struct {
    UpperString string
}

func (uw * UpperWriter) Write(s []byte) (int ,error){
	tmp := strings.ToUpper(string(s))

	uw.UpperString += tmp

	return len(tmp), nil
}