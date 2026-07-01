package cnpj

import (
	"math/rand"
	"time"
)

var rnd=rand.New(rand.NewSource(time.Now().UnixNano()))

func Generate() string{
	base:=make([]rune,12)
	values:=make([]int,12)
	for i:=range base{
		r:=rune(Alphabet[rnd.Intn(len(Alphabet))])
		base[i]=r
		values[i]=value(r)
	}
	dv1:=calculateDV(values,weightsDV1[:])
	values=append(values,dv1)
	dv2:=calculateDV(values,weightsDV2[:])
	return string(base)+string(rune('0'+dv1))+string(rune('0'+dv2))
}

func GenerateFormatted() string{
	s,_:=Format(Generate())
	return s
}
