type Solution struct{
}

func (s *Solution) Encode(strs []string) string {
	if len(strs)==0{
		return ""
	}
	sizes := []string{}
	for _,size:= range strs{
		sizes=append(sizes,strconv.Itoa(len(size)))
	}
	return strings.Join(sizes,",") + "!" + strings.Join(strs,"")
	
}

// //length,length!string
// data[0]= {4,5}
// data[1]={HelloWorld}
// sizes[0]=4
// sizes[1]=5

func (s *Solution) Decode(encoded string) []string {
	if encoded==""{
		return []string{}
	}
	data :=strings.SplitN(encoded,"!",2)
	sizes:= strings.Split(data[0],",")
	str:= []byte(data[1])
	result:=[]string{}
	prev:=0
	for _,size:= range sizes{
		s,_:=strconv.Atoi(size)
		result= append(result,string(str[prev:s+prev]))
		prev+=s
	} 
	
	return result
}
