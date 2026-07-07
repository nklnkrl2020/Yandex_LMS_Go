package main

//=============================================================================================================================
	// Напишите функцию SwapKeysAndValues(m map[string]string) map[string]string, 
	// которая принимает мапу и возвращает новую, в которой ключи и значения поменялись местами.
//=============================================================================================================================

func SwapKeysAndValues(m map[string]string) map[string]string{
	mymap := make(map[string]string)
    for key,zn := range m{
        mymap[zn] = key
    }
    return mymap
}