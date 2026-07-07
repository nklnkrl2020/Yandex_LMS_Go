package main
//=============================================================================================================================
	// Напишите функцию ModifyFile(filename string, pos int, val string),

	// func ModifyFile(filename string, pos int, val string)
	// которая будет изменять содержимое файла с именем filename на значение val, начиная с позиции pos.
	// Для перемещения по файлу используйте функцию os.Seek.
//=============================================================================================================================

import (
    "os"
    
)

func ModifyFile(filename string, pos int, val string){
    w,err := os.OpenFile(filename, os.O_WRONLY | os.O_CREATE, 0600)
    if err != nil{
        return
    }
    _,err = w.Seek(int64(pos),0)
    if err != nil{ 
        return
    }
    w.Write([]byte(val))

}