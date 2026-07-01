package cnpj

import "unicode"

func Validate(c string) bool{
	c=Normalize(c)
	if len(c)!=14 { return false }
	if !unicode.IsDigit(rune(c[12])) || !unicode.IsDigit(rune(c[13])) {
		return false
	}
	values:=make([]int,12)
	for i,r:= range c[:12]{
		values[i]=value(r)
	}
	dv1:=calculateDV(values,weightsDV1[:])
	if dv1!=int(c[12]-'0'){ return false }
	values=append(values,dv1)
	dv2:=calculateDV(values,weightsDV2[:])
	return dv2==int(c[13]-'0')
}
