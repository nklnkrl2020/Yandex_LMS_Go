package main

//=============================================================================================================================
// Напишите программу для чтения JSON-файла и отправкой содержимого в канал.
// Используйте концепцию тайм-аута вместе с контекстом и отменой при чтении.

// Реализуйте функцию:

// func readJSON(ctx context.Context, path string, result chan<- []byte)

// ctx — контекст path — путь к json result — канал, в который нужно вывести прочитанное значение
//=============================================================================================================================

import (
	"context"
	"io"
	"os"
)

func readJSON(ctx context.Context, path string, result chan<- []byte) {
	defer close(result)

	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	buffer := make([]byte, 1024)
	var data []byte

	for {
		select {
		case <-ctx.Done():
			// таймаут или отмена
			return
		default:
			n, err := file.Read(buffer)
			if n > 0 {
				data = append(data, buffer[:n]...)
			}
			if err != nil {
				if err == io.EOF {
					result <- data
				}
				return
			}
		}
	}
}