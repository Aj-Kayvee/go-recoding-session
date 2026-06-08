package main

import (
	"fmt"
	"strings"
)

func ReverseString(str string) string {

	newStr := ""
	for i := len(str) - 1; i >= 0; i-- {
		newStr += string(str[i])
	}
	return newStr
}

func main() {
	fmt.Println(ReverseString("hello"))
	fmt.Println(JoinWords([]string{"h", "e", "l", "l", "o"}))
	fmt.Println(Capitalize("hello"))
	fmt.Println(Punctuate([]string{"hello", "!", "i", "Hope", "you", "are", "fine", "?"}))
	fmt.Println(ChangeA([]string{"hello", "a", "cat", "is", "a", "pet", "but", "an", "animal"}))
	fmt.Println(AppendAn([]string{"onions are delicious"}))
}

// question join words in a slice

// ["h", "e", "l","l", "o"]
// = hello

func JoinWords(str []string) string {

	word := ""
	for _, chars := range str {
		word += chars
	}
	return word
}

// To title case , write a function that capitalize only the first word in a string

func Capitalize(str string) string {
	// newString := strings.Fields(str)

	// for i := 0; i < len(newString); i++ {
	return strings.ToUpper(string(str[0])) + strings.ToLower(str[1:])
	// }
	// return strings.Join(newString, " ")
}

// given a slice of strings join punctuations to the  previous word

// ["hello", "!", "i", "Hope", "you","are", "fine","?"]
// ["hello","a","cat", "is", "a","pet","but", "an", "animal"]
// hello! i hope you are fine?

func Punctuate(str []string) string {
	punct := "?!;:"
	newStr := []string{}

	for i := 0; i < len(str); i++ {
		fmt.Println(newStr)
		if strings.Contains(punct, str[i]) {
			newStr[len(newStr)-1] = newStr[len(newStr)-1] + string(str[i])
			continue
		}
		newStr = append(newStr, string(str[i]))

	}
	return strings.Join(newStr, " ")
}

func ChangeA(str []string) []bool {
	// word := ""
	newStr := []bool{}

	for i := 0; i < len(str); i++ {
		if string(str[i]) == "a" {
			newStr = append(newStr, true)
		} else if string(str[i]) == "an" {
			newStr = append(newStr, false)
		}
	}
	return newStr
}

func AppendAn(str []string) (string, []bool) {

	vowel := "a e i o u h"
	newStr := []bool{}
	newWord := "an"

	for i := 0; i < len(str); i++ {
		if strings.ContainsAny(vowel, str[0]) {
			newStr = append(newStr, true)
		} else {
			newStr = append(newStr, false)
		}
	}
	return newWord, newStr
}

// if the first letter of a word is vowel append true else append an
