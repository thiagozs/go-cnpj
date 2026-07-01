package cnpj

import "unicode"

func value(r rune) int { return int(unicode.ToUpper(r))-48 }

func calculateDV(values []int, weights []int) int {
	sum:=0
	for i:=range weights{
		sum+=values[i]*weights[i]
	}
	rest:=sum%11
	if rest<2 { return 0 }
	return 11-rest
}
