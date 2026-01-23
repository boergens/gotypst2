package text

import "strings"

type Lorem struct{}

// loremWords contains the Lorem Ipsum text split into words.
var loremWords = strings.Fields("Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum.")

func NewLorem(words uint) Str {
	if words == 0 {
		return ""
	}
	var result []string
	for i := uint(0); i < words; i++ {
		result = append(result, loremWords[i%uint(len(loremWords))])
	}
	return Str(strings.Join(result, " "))
}

func (r Lorem) Data() NativeFuncData {
	return NativeFuncData{}
}
