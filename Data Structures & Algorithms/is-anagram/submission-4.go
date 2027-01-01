func isAnagram(s string, t string) bool {


if len(s)!=len(t){
	return false
}
seen:=make(map[rune]int)

for i,val:=range s{
seen[val]++
seen[rune(t[i])]--
}

for _,v:=range seen{
	if v!=0{
		return false
	}
}
return true 
}
