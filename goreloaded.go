package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("not enough arguments")
		return
	}

	input := os.Args[1]
	output := os.Args[2]

	data, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("error reading file:", err)
		return
	}
	dataStr := string(data)
	dataStr = strings.ReplaceAll(dataStr, "(up, ", "(up,")
	dataStr = strings.ReplaceAll(dataStr, "(low, ", "(low,")
	dataStr = strings.ReplaceAll(dataStr, "(cap, ", "(cap,")
	words := strings.Fields(dataStr)
	result := []string{}

	for i := 0; i < len(words); i++ {
		word := words[i]
		result = append(result, word)

		if i+1 < len(words) {
			cmd := words[i+1]
			if checkmulti(cmd) {
				multicmd(&result, cmd)
				i++
				continue
			}
			switch cmd {
			case "(hex)":
				result[len(result)-1] = hexx(word)
				i++
			case "(bin)":
				result[len(result)-1] = BIN(word)
				i++
			case "(up)":
				result[len(result)-1] = strings.ToUpper(word)
				i++
			case "(low)":
				result[len(result)-1] = strings.ToLower(word)
				i++
			case "(cap)":
				result[len(result)-1] = capitalize(word)
				i++
			}
		}
	}

	result = fixarticles(result)
	final := strings.Join(result, " ")
	final = formatPunctuation(final)
	os.WriteFile(output, []byte(final), 0644)
}

func hexx(s string) string {
	n, err := strconv.ParseInt(s, 16, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(n, 10)
}

func BIN(s string) string {
	n, err := strconv.ParseInt(s, 2, 64)
	if err != nil {
		return s
	}
	return strconv.FormatInt(n, 10)
}

func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(string(s[0])) + strings.ToLower(s[1:])
}
func checkmulti(s string) bool {
	if !strings.HasPrefix(s, "(") || !strings.HasSuffix(s, ")") {
		return false
	}
	s = strings.Trim(s, "()")
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return false
	}
	action := strings.TrimSpace(parts[0])
	if action != "up" && action != "low" && action != "cap" {
		return false
	}
	_, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	return err == nil
}

func multicmd(result *[]string, cmd string) {
	cmds := strings.Trim(cmd, "()")
	parts := strings.SplitN(cmds, ",", 2)
	action := strings.TrimSpace(parts[0])
	num, _ := strconv.Atoi(strings.TrimSpace(parts[1]))

	r := *result
	count := 0
	for i := len(r) - 1; i >= 0 && count < num; i-- {
		clean := strings.TrimFunc(r[i], func(c rune) bool {
			return strings.ContainsRune(".,!?:;\"'", c)
		})
		if clean == "" {
			continue
		}
		switch action {
		case "up":
			r[i] = strings.ToUpper(clean) + r[i][len(clean):]
		case "low":
			r[i] = strings.ToLower(clean) + r[i][len(clean):]
		case "cap":
			r[i] = capitalize(clean) + r[i][len(clean):]
		}
		count++
	}
	*result = r
}
func checkpunc(s string) bool {
	punc := ".,!?:;'\""
	for _, c := range s {
		if !strings.ContainsRune(punc, c) {
			return false
		}
	}
	return true
}

func fixarticles(words []string) []string {
	vowels := "aeiouhAEIOU"
	for i := 0; i < len(words)-1; i++ {
		w := words[i]
		if strings.ToLower(w) == "a" {
			if len(words[i+1]) > 0 && strings.ContainsRune(vowels, rune(words[i+1][0])) {
				words[i] = "an"
			}
		}
	}
	return words
}

func splitLeadingPunct(word string) []string {
	punctuation := ".,!?:;"
	runes := []rune(word)

	if len(runes) <= 1 {
		return []string{word}
	}
	if !strings.ContainsRune(punctuation, runes[0]) {
		return []string{word}
	}

	p := string(runes[0])
	rest := string(runes[1:])
	return []string{p, rest}
}

func formatPunctuation(s string) string {
	s = strings.ReplaceAll(s, " ' ", "'")
	s = strings.ReplaceAll(s, " '", "'")
	s = strings.ReplaceAll(s, "' ", "'")

	for _, p := range []string{",", ".", "!", "?", ":", ";"} {
		s = strings.ReplaceAll(s, p, " "+p)
	}

	words := strings.Fields(s)
	res := []string{}

	for _, w := range words {
		split := splitLeadingPunct(w)

		for _, part := range split {
			if strings.ContainsAny(part, ".,!?:;") && len(part) == 1 {
				if len(res) > 0 {
					res[len(res)-1] += part
				} else {
					res = append(res, part)
				}
			} else {
				res = append(res, part)
			}
		}
	}

	return strings.Join(res, " ")
}
