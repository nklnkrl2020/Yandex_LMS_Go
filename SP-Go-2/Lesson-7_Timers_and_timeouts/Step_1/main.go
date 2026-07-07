package main

//=============================================================================================================================
// Сгенерируйте N-е число Фибоначчи.
// Установите ограничение на время вычисления.
// Если число будет вычислено в течение указанного времени, верните число Фибоначчи, в противном случае выдайте ошибку.
// Сигнатура функции:

// func TimeoutFibonacci(n int, timeout time.Duration) (int, error)

// n — номер числа timeout — время на операцию
//=============================================================================================================================

import (
	"errors"
	"time"
)

func TimeoutFibonacci(n int, timeout time.Duration) (int, error) {
	chFlag := make(chan string)

	if n < 0 {
		return 0, errors.New("n must be non-negative")
	}

	if n == 0 || n == 1 {
		return n, nil
	}

	a,b := 0,1
	go func(a,b *int, n int) {
		for i := 0; i < n; i++ {
			*a,*b = *b, *a + *b
		}
		chFlag<-"Done"
	}(&a,&b,n)

	select {
	case <-chFlag:
		return a,nil
	case <-time.After(timeout):
		return 0, errors.New("timeout")
	}
}
