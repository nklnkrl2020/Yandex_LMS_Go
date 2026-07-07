package main
//=============================================================================================================================
	// Напишите функцию

	// func CopyFilePart(inputFilename, outFileName string, startpos int) error
	// которая открывает файл с именем inputFilename на чтение,
	// создаёт файл с именем outFileName и записывает содержимое файла inputFilename с позиции startPos и до конца в файл outFileName.
	// Если возникнет ошибка, верните её. Если все операции прошли без ошибок, верните nil.

	// Не забудьте закрыть файлы после обработки.
//=============================================================================================================================

import (
    	
    "io"
	"os"

)

func CopyFilePart(inputFilename, outFileName string, startpos int) error {
	// Открываем исходный файл
	in, err := os.Open(inputFilename)
	if err != nil {
		return err
	}
	defer in.Close()

	// Создаём выходной файл (перезаписываем)
	out, err := os.Create(outFileName)
	if err != nil {
		return err
	}
	defer out.Close()

	// Переходим на указанную позицию
	_, err = in.Seek(int64(startpos), io.SeekStart)
	if err != nil {
		return err
	}

	// Копируем всё оставшееся содержимое в выходной файл
	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}

	return nil
}