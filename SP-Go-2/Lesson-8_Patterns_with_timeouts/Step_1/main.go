package main

//=============================================================================================================================
// Реализуйте функцию:

// func GeneratePrimeNumbers(stop chan struct{}, prime_nums chan int, N int)
// которая будет генерировать простые числа и писать их в канал prime_nums.
// C помощью функции time.AfterFunc остановите генерацию принудительно через 0.1 секунды

// stop — канал для остановки генерации prime_nums — канал для вывода простых чисел N — число, до которого нужно генерировать числа
//=============================================================================================================================

import (
	"time"
)

// функция проверки простоты
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func GeneratePrimeNumbers(stop chan struct{}, prime_nums chan int, N int) {
	// Через 0.1 секунды отправим сигнал остановки
	time.AfterFunc(100*time.Millisecond, func() {
		close(stop)
	})

	for i := 2; i <= N; i++ {
		select {
		case <-stop:
			// остановка генерации
			close(prime_nums)
			return
		default:
			if isPrime(i) {
				prime_nums <- i
			}
		}
	}

	// если дошли до N раньше времени
	close(prime_nums)
}
