package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		args []string
		want string
		code int
	}{
		{[]string{"1234"}, "mil duzentos e trinta e quatro", 0},
		{[]string{"1.234"}, "mil duzentos e trinta e quatro", 0},
		{[]string{"12,5"}, "doze vírgula cinco", 0},
		{[]string{"-f", "2"}, "duas", 0},
		{[]string{"-catorze", "14"}, "catorze", 0},
		{[]string{"-pt", "16"}, "dezasseis", 0},
		{[]string{"-moeda", "brl", "1234,56"}, "mil duzentos e trinta e quatro reais e cinquenta e seis centavos", 0},
		{[]string{"-moeda", "USD", "2,50"}, "dois dólares e cinquenta centavos", 0},
		{[]string{"-ordinal", "12"}, "décimo segundo", 0},
		{[]string{"-ordinal", "-f", "3"}, "terceira", 0},
		{[]string{"-porcento", "12,5"}, "doze vírgula cinco por cento", 0},
		{[]string{"-inverso", "mil", "e", "um"}, "1001", 0},
		{[]string{"-inverso", "mil e um"}, "1001", 0},

		{[]string{}, "", 2},
		{[]string{"-naoexiste", "1"}, "", 2},
		{[]string{"-moeda", "xyz", "1"}, "", 2},
		{[]string{"abc"}, "", 1},
		{[]string{"-ordinal", "abc"}, "", 1},
		{[]string{"-ordinal", "0"}, "", 1},
		{[]string{"-inverso", "banana"}, "", 1},
	}
	for _, tt := range tests {
		var stdout, stderr bytes.Buffer
		code := run(tt.args, &stdout, &stderr)
		got := strings.TrimSpace(stdout.String())
		if code != tt.code || got != tt.want {
			t.Errorf("run(%q) = %q, código %d; quero %q, código %d (stderr: %s)",
				tt.args, got, code, tt.want, tt.code, stderr.String())
		}
		if code != 0 && stderr.Len() == 0 {
			t.Errorf("run(%q): erro sem mensagem", tt.args)
		}
	}
}
