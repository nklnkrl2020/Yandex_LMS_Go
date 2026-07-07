package main

//=============================================================================================================================
	// Функция Multiply(a, b int) int (пакет main) возвращает произведение двух переданных чисел. 
	// Напишите тест TestMultiply(t *testing.T) для проверки корректности работы.

	// Примечания
	// Функцию Multiply(a, b int) int реализовывать не нужно.
//=============================================================================================================================

import "testing"

func Multiply(a,b int) int {
	return a*b
}

func TestMultiply(t *testing.T){
    got :=  Multiply(10,10)
    expected := 100
    if (got != expected){
        	 t.Fatalf("Multiply(10,10)=%d; want %d",got,expected)
        }
}