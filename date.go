package extenso

import "time"

var months = [...]string{
	"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho",
	"agosto", "setembro", "outubro", "novembro", "dezembro",
}

// Date escreve a data de t por extenso, como no fecho de um contrato.
//
//	Date(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC))
//	// "quinze de dezembro de dois mil e vinte e seis"
//
// O dia 1 sai como "primeiro", o costume no Brasil. Com a opção [Portugal],
// sai como "um".
//
// A data é lida no fuso de t. Hora, minuto e segundo são ignorados.
func Date(t time.Time, opts ...Option) string {
	o := fold(opts) &^ Feminine
	year, month, day := t.Date()

	d := "primeiro"
	if day != 1 || o&Portugal != 0 {
		d = cardinal(groupsFromUint(uint64(day)), o)
	}
	return d + " de " + months[month-1] + " de " + Number(int64(year), o)
}
