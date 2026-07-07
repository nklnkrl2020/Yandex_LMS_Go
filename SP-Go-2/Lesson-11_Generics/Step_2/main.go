package main

//=============================================================================================================================
	// Напишите универсальную функцию Filter

	// func Filter[T any](arr []T, predicate func(T) bool) []T
	// которая фильтрует слайс данных по условию predicate
//=============================================================================================================================

func Filter[T any](arr []T, predicate func(T) bool) []T {
	answ := make([]T,0)

	for _,n := range arr {
		if ok := predicate(n); ok {
			answ = append(answ, n)
		}
	}

	return answ
}