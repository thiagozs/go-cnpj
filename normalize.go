package cnpj

import "unicode"

func Normalize(v string) string {
	out:=make([]rune,0,len(v))
	for _,r:=range v{
		if unicode.IsLetter(r)||unicode.IsDigit(r){
			out=append(out,unicode.ToUpper(r))
		}
	}
	return string(out)
}
