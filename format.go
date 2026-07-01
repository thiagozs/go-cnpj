package cnpj

import "fmt"

func Format(v string)(string,error){
	v=Normalize(v)
	if len(v)!=14 { return "",ErrInvalidLength }
	return fmt.Sprintf("%s.%s.%s/%s-%s",v[:2],v[2:5],v[5:8],v[8:12],v[12:]),nil
}
