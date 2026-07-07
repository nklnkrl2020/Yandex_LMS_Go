package main

//=============================================================================================================================
	// Реализуйте функцию
	// DeserializeStringMap(data string) (map[string]string, error)

	// которая принимает строку JSON и возвращает map[string]string.
	// Если входная строка не является корректным JSON-объектом, функция должна вернуть ошибку.
//=============================================================================================================================

import (
	"encoding/json"
)

func DeserializeStringMap(data string) (map[string]string, error) {
	byteData := []byte(data)
	answ := map[string]string{}

	err := json.Unmarshal(byteData, &answ)
	if err != nil {
		return nil, err
	}

	return answ, err
}