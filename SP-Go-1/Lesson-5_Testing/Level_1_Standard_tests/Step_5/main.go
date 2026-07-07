package main

//=============================================================================================================================
	// Функция GetUTFLength(input []byte) (int, error) возвращает длину строки UTF8 и ошибку ErrInvalidUTF8 (в случае возникновения).
	// Напишите тест, который бы проверял возвращаемые функцией значения.
//=============================================================================================================================

import (
	"testing"
	//"errors"
)

func TestGetUTFLength(t *testing.T){
	 tests:= []struct{
		name string
		input []byte
		want int
		wantErr error
	}{
		{
			name : "NoOshibok",
			input : []byte("hello"),
			want : 5,
			wantErr : nil,
		},
		{
			name : "Oshibka",
			input : []byte("привет"),
			want : 6,
			wantErr : nil,
		},
		{
			name: "invalid UTF-8",
			input: []byte{0xff, 0xfe, 0xfd},
			want: 0,
			wantErr: ErrInvalidUTF8,
		},
	}
	
	for _,tt :=range tests{
		t.Run(tt.name, func(t *testing.T) {
			got,err := GetUTFLength(tt.input)
			if err != tt.wantErr{
				t.Fatalf(`GetUTFLength(%q) = %q, want %q`, tt.input, got, tt.want)
			}

			if got != tt.want{
				t.Fatalf(`GetUTFLength(%q) = %q, want %q`, tt.input, got, tt.want)
			}
		})
	}
	
}