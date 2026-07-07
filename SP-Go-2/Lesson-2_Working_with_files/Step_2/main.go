package main
//=============================================================================================================================
	// Напишите функцию

	// func LineByNum(inputFilename string, lineNum int) string

	// которая получает в качестве параметров имя файла и номер строки,
	// а возвращает текст строки по её порядковому номеру в файле.
	// Если строки с указанным номером найти не удаётся, верните пустую строку.
//=============================================================================================================================

import(
	"bufio"
	//"io"
	"os"    
)

func LineByNum(inputFilename string, lineNum int) string{
    f,err := os.Open(inputFilename)
    if err != nil{
        return ""
    }
    current :=0
    fileScanner := bufio.NewScanner(f)
    for fileScanner.Scan() {
        
        if current == lineNum{
            return fileScanner.Text()
        }
        current++
    }
    if err := fileScanner.Err(); err != nil {
        return "" // ошибка чтения
    }
    return ""
}