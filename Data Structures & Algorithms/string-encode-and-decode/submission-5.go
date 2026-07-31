type Solution struct{
}

func (s *Solution) Encode(strs []string) string {
	if len(strs) == 0{
		return ""
	}
	sizes := []string{}
	for _, str := range strs{
		sizes = append(sizes, strconv.Itoa(len(str)))
	}
	
	return strings.Join(sizes, ",") + "!" + strings.Join(strs,"")
}

func (s *Solution) Decode(encoded string) []string {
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
