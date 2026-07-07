package main

import (
	"testing"
	"reflect"
)

//=============================================================================================================================
// Напишите тест для функции:

//     func Contains(numbers []int, target int) bool{
//     for _, num := range numbers {
//         if num == target {
//             return true
//         }
//     }
//     return false
// }
//=============================================================================================================================

	func Contains(numbers []int, target int) bool{
	    for _, num := range numbers {
	        if num == target {
	            return true
	        }
	    }
	    return false
	}

	func TestContains(t * testing.T){
		tests := []struct {
			name string
			input []int
			target int
			expected bool
		}{
			{
				name: "True",
				input: []int{1,2,3,4,5},
				target: 3,
				expected: true,
			},
			{
				name: "False",
				input: []int{1,2,3,4,5},
				target: 10,
				expected: false,
			},
			{
				name: "empty val",
				input: []int{},
				target: 10,
				expected: false,
			},
		}
		for _,v := range tests{
			t.Run(v.name,func(t *testing.T) {

				expected := Contains(v.input,v.target)

				if !reflect.DeepEqual(v.expected, expected) {
					t.Errorf("expected %v, got %v",v.expected, expected)
				}
			})
		}
	}