package main
//=============================================================================================================================
	// Напишите программу с функцией

	// func ReadContent(filename string) string
	// которая принимает на вход путь к файлу, а возвращает его содержимое.

	// Если возникнет любая ошибка, возвращайте пустую строку.
//=============================================================================================================================

import (
	"io"
	"os"
)

func ReadContent(filename string) string{
    f,err := os.Open(filename)
    //defer f.Close()
    if err != nil{
        return ""
    }
    var fullData []byte
    buffer := make([]byte,100)
    for {
       n,err :=  f.Read(buffer)
        if err == io.EOF{
            break
        }
        if err != nil{
            return ""
        }
        fullData = append(fullData,buffer[:n]...)
    }   
    return string(fullData)
}