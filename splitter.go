// TEST: go run splitter.go test\accept.cpp
package main

func isWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r'
}

func isSingleSymbol(ch byte) bool {
	switch ch {
	case '=', '+', '-', '*', '/', '(', ')', ';':
		return true
	default:
		return false
	}
}

// slice lexeme ([]string)
func split(source string) []string {
	var lexemes []string
	var buffer []byte

	// buffer -> slice lexemes
	flush := func() {
		if len(buffer) > 0 {
			lexemes = append(lexemes, string(buffer))
			buffer = buffer[:0]
		}
	}

	for i := 0; i < len(source); i++ {
		ch := source[i]

		// whitespace
		if isWhitespace(ch) {
			flush()
			continue
		}

		// operator/delimiter
		if isSingleSymbol(ch) {
			flush()
			lexemes = append(lexemes, string(ch))
			continue
		}

		// huruf, angka, ".", "_", dll
		buffer = append(buffer, ch)
	}

	// sisa char terakhir di buffer
	flush()
	return lexemes
}

// TEMPORARY:
// func main() {
// 	if len(os.Args) < 2 {
// 		fmt.Println("Syntax Error")
// 		return
// 	}

// 	content, err := os.ReadFile(os.Args[1])
// 	if err != nil {
// 		fmt.Println("Syntax Error")
// 		return
// 	}

// 	lexemes := split(string(content))
// 	fmt.Printf("%q\n", lexemes)
// }
