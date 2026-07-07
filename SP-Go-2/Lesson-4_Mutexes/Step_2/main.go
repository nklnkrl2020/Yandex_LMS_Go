package main
//=============================================================================================================================
	// Напишите потокобезопасный счётчик

	// type Counter struct {
	//     value int
	//     mu    sync.RWMutex
	// }
	// Реализуйте следующий интерфейс

	// type Сount interface{
	//     Increment() // увеличение счётчика на единицу
	//     GetValue() int // получение текущего значения
	// }
//=============================================================================================================================

import "sync"

type Counter struct {
    value int
    mu    sync.RWMutex
}

type Сount interface{
    Increment() // увеличение счётчика на единицу
    GetValue() int // получение текущего значения
}

func (c *Counter) Increment(){
    c.mu.Lock()
    c.value++
    c.mu.Unlock()
}

func (c *Counter) GetValue() int{
    var tmp int
    c.mu.Lock()
    tmp = c.value
    c.mu.Unlock()
    return tmp
}