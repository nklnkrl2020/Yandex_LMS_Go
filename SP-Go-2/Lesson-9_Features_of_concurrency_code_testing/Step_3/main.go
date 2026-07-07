package main

//=============================================================================================================================
// Напишите тест для функции:

// func ReverseString(input string) string {
//     runes := []rune(input)
//     for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
//         runes[i], runes[j] = runes[j], runes[i]
//     }
//     return string(runes)
// }
//=============================================================================================================================

import (
	"testing"
	"reflect"
)

func ReverseString(input string) string {
    runes := []rune(input)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}

func TestReverseString(t * testing.T){
	
	tests := []struct{
		name string
		input string
		expected string
	}{
		{
			name: "first",
			input: "qwerty",
			expected: "ytrewq",	
		},
		{
			name: "second",
			input: "q",
			expected: "q",	
		},
		{
			name: "third",
			input: "ava",
			expected: "ava",	
		},
		{
			name: "fhour",
			input: "",
			expected: "",	
		},
	}

	for _,v := range tests {
		t.Run(v.name,func(t *testing.T) {

			expected := ReverseString(v.input)

			if !reflect.DeepEqual(v.expected, expected) {
				t.Errorf("expected %v, got %v",v.expected, expected)
			}
		})
	}

}