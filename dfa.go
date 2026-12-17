package main

const rejected = "rejected"

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func dfaVariable(s string) string {
	state := 0
	for _, r := range s {
		switch state {
		case 0:
			if isLetter(r) || r == '_' {
				state = 1
			} else {
				return rejected
			}
		case 1:
			if !(isLetter(r) || isDigit(r) || r == '_') {
				return rejected
			}
		}
	}
	if state == 1 {
		return "VAR"
	}
	return rejected
}

func dfaInteger(s string) string {
	state := 0
	for _, r := range s {
		if !isDigit(r) {
			return rejected
		}
		state = 1
	}
	if state == 1 {
		return "INT_LIT"
	}
	return rejected
}

func dfaAssignOp(s string) string {
	if s == "=" {
		return "ASSIGN"
	}
	return rejected
}

func dfaArithOp(s string) string {
	switch s {
	case "+", "-", "*", "/":
		return "ARITH_OP"
	}
	return rejected
}

func dfaDelimiter(s string) string {
	switch s {
	case "(":
		return "LPAREN"
	case ")":
		return "RPAREN"
	case ";":
		return "SEMI"
	}
	return rejected
}

var dfas = []func(string) string{
	dfaVariable, dfaInteger, dfaAssignOp, dfaArithOp, dfaDelimiter,
}

func classify(parts []string) ([]string, bool) {
	var tokens []string
	for _, p := range parts {
		tok := rejected
		for _, d := range dfas {
			if tok = d(p); tok != rejected {
				break
			}
		}
		if tok == rejected {
			return nil, false
		}
		tokens = append(tokens, tok)
	}
	return tokens, true
}
