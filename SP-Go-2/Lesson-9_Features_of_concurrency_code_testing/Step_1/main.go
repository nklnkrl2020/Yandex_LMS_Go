package main

//=============================================================================================================================
	// Функция 
	// SortIntegers(numbers []int) (пакет main)
	// сортирует переданный слайс в порядке увелечения значений.
	// Напишите тест, который проверит корректности работы функции.
//=============================================================================================================================

import (
	"reflect"
	"testing"
)

func SortIntegers(numbers []int) {
	
}

func TestSortIntegers(t *testing.T) {
	tests := []struct{
		name 	string
		input 	[]int
		output 	[]int

	}{{
		name : 	"random_var",
		input: 	[]int{4,5,1,2,6,8},
		output: []int{1,2,4,5,6,8},
	},
	{
		name: "already sorted",
		input: []int{1,2,3,4,5,6},
		output: []int{1,2,3,4,5,6},
		
	},
	{
		name: "singl value",
		input: []int{100},
		output: []int{100},
	},
	{
		name: "empty value",
		input: []int{},
		output: []int{},
	},
	{
		name: "duplicat value",
		input: []int{1,2,3,1,2},
		output: []int{1,1,2,2,3},
	},
	}
	for _,tt := range tests {
		t.Run(tt.name,func(t *testing.T) {
			inpitCopy := make([]int,len(tt.input))
			copy(inpitCopy,tt.input)

			SortIntegers(inpitCopy)

			if !reflect.DeepEqual(inpitCopy, tt.output) {
				t.Errorf("expected %v, got %v", tt.output, inpitCopy)
			}

		})
	}
}