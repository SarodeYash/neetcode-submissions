func productExceptSelf(nums []int) []int {

n:=len(nums)
res:=make([]int,0,n)

for i:=0;i<n;i++{
	prod:=1
	for j:=0;j<n;j++{
		if i==j{
			continue 
		}
		prod*=nums[j]
	}
	res=append(res,prod)
}
return res

}
