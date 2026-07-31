func twoSum(numbers []int, target int) []int {
result:= make([]int,0,len(numbers))
//var temp int
for i:=0;i<len(numbers);i++{
temp:=target-numbers[i]
for j:=i+1;j<len(numbers);j++{
if numbers[j]==temp{
	result=append(result,i+1)
 	result=append(result,j+1)
	fmt.Println(result)
}}}
return result
}
