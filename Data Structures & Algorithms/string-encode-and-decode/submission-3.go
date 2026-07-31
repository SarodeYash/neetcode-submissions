type Solution struct{
}

func (s *Solution) Encode(strs []string) string {
	sizes := []string{}
	for _, str := range strs{
		sizes = append(sizes, strconv.Itoa(len(str)))
	}

	if len(sizes) == 0{
		return ""
	}

	var res1 string = sizes[0]
	var res2 string = strs[0]
	for i := 1; i<len(sizes); i++{
		res1 += "," + sizes[i]
		res2 += strs[i]
	}
	
	return res1+"!"+res2
}

func (s *Solution) Decode(encoded string) []string {
	fmt.Println("hi",encoded)
	if encoded == ""{
		return []string{}
	}
	parts := strings.SplitN(encoded, "!", 2)
	sizes := strings.Split(parts[0], ",")
	var res []string
	str := []byte(parts[1])
	prev := 0
	for _, size := range sizes{
		s, _ := strconv.Atoi(size)
		res = append(res, string(str[prev:s+prev]))
		prev += s
	}

	return res
}
