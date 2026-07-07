package main
//=============================================================================================================================
	// Реализуйте функцию:

	// func ParallelMapCtx(ctx context.Context, inputs []int, fn func(int) int, workers int) ([]int, error)
	// Каждый элемент из inputs должен быть обработан функцией fn в отдельной горутине (не более workers одновременно).
	// Функция fn принимает элемент из inputs и возвращает результат обработки этого элемента.
	// Если контекст ctx завершён (например, из-за таймаута), функция должна немедленно вернуть ошибку ctx.Err().
	// Результат — слайс, где на i-м месте результат обработки inputs[i] через функцию fn.
	// Реализация должна использовать пул горутин (workers). Последовательные решения не принимаются.
	// Используйте sync.WaitGroup, каналы и context.
//=============================================================================================================================

import (
	"context"
	"sync"
)

func ParallelMapCtx(ctx context.Context, inputs []int, fn func(int) int, workers int) ([]int, error) {
	var wg sync.WaitGroup

	sem := make(chan struct{}, workers)
	res := make([]int, len(inputs))

	for i := range inputs {
		wg.Add(1)

		go func (i int)  {
			defer wg.Done()
			
			select {
			case <- ctx.Done():
				return
			case sem <- struct{}{}:
				defer func() { <-sem }() // Освобождаем слот
			}

			res[i] = fn(inputs[i])

		}(i)
	}

	wg.Wait()

	if err := ctx.Err(); err != nil{
		return nil, ctx.Err()
	}
	return res, nil
	
}