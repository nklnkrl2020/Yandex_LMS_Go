package main
//=============================================================================================================================
	// Напишите функцию

	// func Copy(r io.Reader, w io.Writer, n uint) error
	// которая копирует n байт из r в w.

	// Если количество байт, доступных для чтения, меньше n, функция должна копировать все данные. Если возникает ошибка — возвращать её.
//=============================================================================================================================


import (
	"io"
)

func Copy(r io.Reader, w io.Writer, n uint) error{
	data, err := io.ReadAll(r) // читаем все данные из r
	if err != nil{
		return err
	}
	if len(data) < int(n){
		_,err = w.Write(data)
		if err != nil{
			return err
		}
        return nil
	}
	_,err = w.Write(data[:n])
	if err != nil{
		return err
	}
	return nil
}