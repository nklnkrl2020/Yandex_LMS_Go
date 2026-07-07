package main

//=============================================================================================================================
	// Напишите тест для функции, которая проверяет, являются ли слова анаграммами:

	//     func AreAnagrams(str1, str2 string) bool {
	//         str1 = strings.ToLower(str1)
	//         str2 = strings.ToLower(str2)

	//         if len(str1) != len(str2) {
	//             return false
	//         }

	//         // Convert strings to slices of runes for sorting
	//         r1 := []rune(str1)
	//         r2 := []rune(str2)

	//         sort.Slice(r1, func(i, j int) bool {
	//             return r1[i] < r1[j]
	//         })

	//         sort.Slice(r2, func(i, j int) bool {
	//             return r2[i] < r2[j]
	//         })

	//         return string(r1) == string(r2)
	//     }
//=============================================================================================================================

import (
	"testing"
	"reflect"
	"strings"
	"sort"
)

func AreAnagrams(str1, str2 string) bool {
	str1 = strings.ToLower(str1)
	str2 = strings.ToLower(str2)

	if len(str1) != len(str2) {
		return false
	}

	// Convert strings to slices of runes for sorting
	r1 := []rune(str1)
	r2 := []rune(str2)

	sort.Slice(r1, func(i, j int) bool {
		return r1[i] < r1[j]
	})

	sort.Slice(r2, func(i, j int) bool {
		return r2[i] < r2[j]
	})

	return string(r1) == string(r2)
}

func TestAreAnagrams(t * testing.T) {
	tests := []struct{
		name string
		input_1 string
		input_2 string
		expected bool
	}{
		{
			name: "first",
			input_1: "late",
			input_2: "tale",
			expected: true,
		},
		{
			name: "second",
			input_1: "ava",
			input_2: "ava",
			expected: true,
		},
		{
			name: "three",
			input_1: "qwerty",
			input_2: "ytrewq",
			expected: true,
		},
		{
			name: "thour",
			input_1: "",
			input_2: "",
			expected: true,
		},
		{
			name: "five",
			input_1: "q",
			input_2: "q",
			expected: true,
		},
        {
			name: "six",
			input_1: "ava",
			input_2: "aba",
			expected: false,
		},
        {
			name: "seven",
			input_1: "qa",
			input_2: "q",
			expected: false,
		},
	}

	for _,v := range tests {
		t.Run(v.name,func(t *testing.T) {
			expected := AreAnagrams(v.input_1,v.input_2)

			if (!reflect.DeepEqual(v.expected,expected)){
				t.Errorf("expected %v, got %v",v.expected, expected)
			}
		})
	}

}