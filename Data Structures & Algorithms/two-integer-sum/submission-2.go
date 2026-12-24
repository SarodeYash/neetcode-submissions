func twoSum(nums []int, target int) []int {

   prevmap:= make(map[int]int)

   for i,n:= range nums{
	value:=target - n
	if j, found := prevmap[value];found{
		return []int{j,i }
	}
	prevmap[n]=i
   }
   return []int{} 
}
