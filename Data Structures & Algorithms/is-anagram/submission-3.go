func isAnagram(s string, t string) bool {
if len(s)!=len(t){
	return false
}

seen:=make(map[byte]int)
seen1:=make(map[byte]int)
result:=true

for i:=0;i<len(s);i++{
	seen[s[i]]++
	seen1[t[i]]++
}

for key,v:= range seen1{
	if seen[key]!=v{
		result=false
	}
}
return result
}
