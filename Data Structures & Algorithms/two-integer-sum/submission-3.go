func twoSum(nums []int, target int) []int {
    seen:=make(map[int]int)
	for i,val:=range nums{
		temp:=target-val
		if v,found:=seen[temp];found{
			return []int{v,i}
		}
		seen[val]=i
	}
	return []int{}
}
