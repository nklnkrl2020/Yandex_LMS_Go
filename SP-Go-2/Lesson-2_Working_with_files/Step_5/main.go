package main
//=============================================================================================================================
	// Представьте, что программа пишет лог-файлы, где каждая строка начинается с даты формата dd.MM.YYYY.
	// Ваша задача — написать функцию

	// func ExtractLog(inputFileName string, start, end time.Time) ([]string, error)
	// которая вернёт строки «лога», которые созданы в указанный диапазон времени [start..end].

	// Если ни одна строка не попала в указанный диапазон, должна вернуться ошибка.
//=============================================================================================================================

import (
    "os"
    "errors"
    "time"
    "strings"
    "bufio"
)

func ExtractLog(inputFileName string, start, end time.Time) ([]string, error){
    file,err := os.OpenFile(inputFileName,os.O_RDONLY, 0600)
    if err != nil{
        return nil,err
    }
    str := make([]string,0)
    //buffer := make([]byte,0)
    var flag bool = false
    fileScanner := bufio.NewScanner(file)
    for fileScanner.Scan(){
        if strings.HasPrefix(fileScanner.Text(), start.Format("02.01.2006")){
            flag = true
        }
        if flag{
            str = append(str, fileScanner.Text())
        }
        if strings.HasPrefix(fileScanner.Text(), end.Format("02.01.2006")){
            flag = false
        }
    }
    if err := fileScanner.Err(); err != nil {
        return nil,err // ошибка чтения
    }
	if len(str) == 0{
        return nil,errors.New("nichego ne naideno")
    }
    return str,nil
}