package main

const (
	q0    = 0
	q1    = 1 // final state
	qDead = -1
)

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

// -> token: VAR
func dfaVariable(lexeme string) bool {
	state := q0
	for i := 0; i < len(lexeme); i++ {
		ch := lexeme[i]
		switch state {
		case q0:
			if isLetter(ch) || ch == '_' {
				state = q1
			} else {
				state = qDead
			}
		case q1:
			if isLetter(ch) || isDigit(ch) || ch == '_' {
				state = q1
			} else {
				state = qDead
			}
		case qDead:
			state = qDead
		}
	}
	return state == q1
}

// -> token: INT_LIT
func dfaInteger(lexeme string) bool {
	state := q0
	for i := 0; i < len(lexeme); i++ {
		ch := lexeme[i]
		switch state {
		case q0:
			if isDigit(ch) {
				state = q1
			} else {
				state = qDead
			}
		case q1:
			if isDigit(ch) {
				state = q1
			} else {
				state = qDead
			}
		case qDead:
			state = qDead
		}
	}
	return state == q1
}

// -> token: ASSIGN
func dfaAssignOp(lexeme string) bool {
	state := q0
	for i := 0; i < len(lexeme); i++ {
		ch := lexeme[i]
		switch state {
		case q0:
			if ch == '=' {
				state = q1
			} else {
				state = qDead
			}
		case q1:
			// char stlh '=', ke qDead
			state = qDead
		case qDead:
			state = qDead
		}
	}
	return state == q1
}

// -> token: ARITH_OP
func dfaArithOp(lexeme string) bool {
	state := q0
	for i := 0; i < len(lexeme); i++ {
		ch := lexeme[i]
		switch state {
		case q0:
			if ch == '+' || ch == '-' || ch == '*' || ch == '/' {
				state = q1
			} else {
				state = qDead
			}
		case q1:
			state = qDead
		case qDead:
			state = qDead
		}
	}
	return state == q1
}

// -> token: LPAREN, RPAREN, SEMI
func dfaDelimiter(lexeme string) bool {
	state := q0
	for i := 0; i < len(lexeme); i++ {
		ch := lexeme[i]
		switch state {
		case q0:
			if ch == '(' || ch == ')' || ch == ';' {
				state = q1
			} else {
				state = qDead
			}
		case q1:
			state = qDead
		case qDead:
			state = qDead
		}
	}
	return state == q1
}

// []string (lexemes) ke []string (tokens)
func multiDFA(lexemes []string) ([]string, bool) {
	var tokens []string

	for _, lex := range lexemes {
		if dfaVariable(lex) {
			tokens = append(tokens, "VAR")
		} else if dfaInteger(lex) {
			tokens = append(tokens, "INT_LIT")
		} else if dfaAssignOp(lex) {
			tokens = append(tokens, "ASSIGN")
		} else if dfaArithOp(lex) {
			tokens = append(tokens, "ARITH_OP")
		} else if dfaDelimiter(lex) {
			switch lex {
			case "(":
				tokens = append(tokens, "LPAREN")
			case ")":
				tokens = append(tokens, "RPAREN")
			case ";":
				tokens = append(tokens, "SEMI")
			}
		} else {
			return nil, false
		}
	}

	return tokens, true
}
