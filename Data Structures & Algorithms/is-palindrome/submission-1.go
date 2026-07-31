func isPalindrome(s string) bool {

newstr:=""

for _,c	:=range s{

if c >= 'a' && c <= 'z' || c >= '0' && c <='9' {
newstr+=string(c)
}else if (c>='A' && c<='Z'){
newstr+=string(c+'a'-'A')
}
}
runes:=reverse(newstr)
return newstr==runes
}

func reverse(newstr string) string {
	runes:=[]rune(newstr)
	n:=len(runes)
	for i:=0;i< n/2;i++{
		runes[i], runes[n-1-i]=runes[n-1-i],runes[i]
	}
	return string(runes)
}