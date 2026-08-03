func productExceptSelf(nums []int) []int {

n:=len(nums)
res:=make([]int,n)
zerocnt:=0
prod:=1
for _,n:=range nums{
	if n!=0{
		prod*=n	
	}else {
	zerocnt++
	}
}

if zerocnt > 1{
	return res
}
for i,val:=range nums{
	if zerocnt > 0{
		if val==0{
			res[i]=prod
		}else{
			res[i]=0
		}
	}else{
		res[i]=prod/val
	}
}
return res
}
