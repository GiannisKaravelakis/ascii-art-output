package internal

func PositionalMap(argument string, subarg string) []int {
	var positional_map []int

	for i := 0; i <= len(argument)-len(subarg); i++ {
		if argument[i:i+len(subarg)] == subarg {
			times := len(subarg)
			for times > 0 {
				positional_map = append(positional_map, i)
				i++
				times--
			}
		}
	}
	return positional_map
}
