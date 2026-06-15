package algorithms

import "strings"

func DirectSearch(text, pattern string) bool {
	text = strings.ToLower(text)
	pattern = strings.ToLower(pattern)
	if pattern == "" {
		return true
	}
	if len(pattern) > len(text) {
		return false
	}
	for i := 0; i <= len(text)-len(pattern); i++ {
		j := 0
		for j < len(pattern) && text[i+j] == pattern[j] {
			j++
		}
		if j == len(pattern) {
			return true
		}
	}
	return false
}

func QuickSortStrings(items []string) {
	if len(items) < 2 {
		return
	}
	quickSortStringsRange(items, 0, len(items)-1)
}

func quickSortStringsRange(items []string, low, high int) {
	if low >= high {
		return
	}
	p := hoarePartition(items, low, high)
	quickSortStringsRange(items, low, p)
	quickSortStringsRange(items, p+1, high)
}

func hoarePartition(items []string, low, high int) int {
	pivot := items[(low+high)/2]
	i := low - 1
	j := high + 1
	for {
		for {
			i++
			if items[i] >= pivot {
				break
			}
		}
		for {
			j--
			if items[j] <= pivot {
				break
			}
		}
		if i >= j {
			return j
		}
		items[i], items[j] = items[j], items[i]
	}
}
