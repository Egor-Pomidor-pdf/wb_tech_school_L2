package main

import (
	"testing"
)

func TestUnPackingString(t *testing.T) {
	tests := []struct {
		input    string
		want     string
		wantErr  bool
	}{
		{"a4bc2d5e", "aaaabccddddde", false},
		{"abcd", "abcd", false},
		{"45", "", true},              // ошибка: начинается с цифры
		{"", "", false},               // пустая строка
		{"qwe\\4\\5", "qwe45", false}, // экранирование
		{"qwe\\45", "qwe44444", false},
		{"a0", "", false},             // ноль повторов
	}

	for _, tt := range tests {
		got, err := unPackingString(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("unPackingString(%q) error = %v, wantErr %v",
				tt.input, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("unPackingString(%q) = %q, want %q",
				tt.input, got, tt.want)
		}
	}
}
