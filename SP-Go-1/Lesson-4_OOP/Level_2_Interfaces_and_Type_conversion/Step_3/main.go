package main

//=============================================================================================================================
	// Создайте интерфейс Logger с методом Log(message string), который будет записывать сообщение в журнал.
	// Создайте пользовательский тип LogLevel типа string, сделайте константные значения типа LogLevel со значениями Error и Info.
	// Создайте структуру Log с полем Level типа LogLevel.
	// Реализуйте метод Log с параметром типа string (текст ошибки),
	// который в зависимости от текущего LogLevel выводит сообщение ERROR: *текст ошибки* или INFO: *текст ошибки*.
//=============================================================================================================================

import (
    "fmt"
    
)

type Logger interface{
    Log(message string)
}
type LogLevel string

const (
    Error LogLevel = "Error"
    Info LogLevel = "Info"
)
type Log struct{
    Level LogLevel
}

func (l Log) Log(message string){
    if l.Level == Error{
    	fmt.Printf("ERROR: %s\n",message)
    }
    if l.Level == Info{
    	fmt.Printf("INFO: %s\n",message)
    }
}