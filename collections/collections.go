package collections

func RotateLeft(s []int, n int) []int {
	if len(s) == 0 {
		return []int{}
	}
	n %= len(s)
	if n < 0 {
		n += len(s)
	}
	result := make([]int, 0, len(s))
	result = append(result, s[n:]...)
	result = append(result, s[:n]...)
	return result
}

func Unique(s []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(s))
	for _, item := range s {
		if seen[item] {
			continue
		}
		seen[item] = true
		result = append(result, item)
	}
	return result
}
