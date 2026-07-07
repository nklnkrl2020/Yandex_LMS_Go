package main

//=============================================================================================================================
	// Напишите тест для функции DeleteVowels(s string) string, 
	// которая должна удалять все гласные из строки английского языка (y гласной не считается).

	// Примечания
	// Используйте table driven testing. Функцию DeleteVowels реализовывать не нужно.
//=============================================================================================================================

import "testing"

func TestDeleteVowels(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "vowel letters",
			value: "aeuoeu",
			want:  "",
		},
		{
			name:  "consonant letters",
			value: "qwrtyp",
			want:  "qwrtyp",
		},
		{
			name:  "norm test",
			value: "qwertyuiop",
			want:  "qwrtyp",
		},
	}

	// перебор всех тестов
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := DeleteVowels(tc.value)
			if got != tc.want {
				t.Fatalf("DeleteVowels(%s) = %s; want %s", tc.value, got, tc.want)
			}
		})
	}
}
