package calc

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode"
)

var errParse = errors.New("invalid expression")

// Try evaluates expr and returns the formatted result. Non-expressions,
// invalid syntax and non-finite results return ok=false.
func Try(expr string) (string, bool) {
	if strings.TrimSpace(expr) == "" {
		return "", false
	}
	v, err := eval(expr)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return "", false
	}
	return Format(v), true
}

func eval(expr string) (float64, error) {
	p := &parser{s: expr}
	v, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	p.skipSpaces()
	if p.pos != len(p.s) {
		return 0, errParse
	}
	return v, nil
}

// Format renders a float for calculator/converter display without floating
// point noise: up to 10 significant digits, trimming trailing zeros.
func Format(v float64) string {
	if v == 0 {
		return "0"
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ""
	}
	abs := math.Abs(v)
	if abs >= 1e12 || abs < 1e-6 {
		return strconv.FormatFloat(v, 'g', 10, 64)
	}
	sig := int(math.Floor(math.Log10(abs))) + 1
	decimals := 10 - sig
	if decimals < 0 {
		decimals = 0
	}
	if decimals > 10 {
		decimals = 10
	}
	factor := math.Pow10(decimals)
	rounded := math.Round(v*factor) / factor
	s := strconv.FormatFloat(rounded, 'f', decimals, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

type parser struct {
	s   string
	pos int
}

func (p *parser) skipSpaces() {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t' || p.s[p.pos] == '\n' || p.s[p.pos] == '\r') {
		p.pos++
	}
}

func (p *parser) peek() byte {
	p.skipSpaces()
	if p.pos >= len(p.s) {
		return 0
	}
	return p.s[p.pos]
}

func (p *parser) parseExpr() (float64, error) {
	v, err := p.parseTerm()
	if err != nil {
		return 0, err
	}
	for {
		c := p.peek()
		if c != '+' && c != '-' {
			break
		}
		p.pos++
		r, err := p.parseTerm()
		if err != nil {
			return 0, err
		}
		if c == '+' {
			v += r
		} else {
			v -= r
		}
	}
	return v, nil
}

func (p *parser) parseTerm() (float64, error) {
	v, err := p.parseUnary()
	if err != nil {
		return 0, err
	}
	for {
		c := p.peek()
		if c != '*' && c != '/' {
			break
		}
		p.pos++
		r, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if c == '*' {
			v *= r
		} else {
			if r == 0 {
				return 0, errParse
			}
			v /= r
		}
	}
	return v, nil
}

func (p *parser) parseUnary() (float64, error) {
	c := p.peek()
	if c == '+' {
		p.pos++
		return p.parseUnary()
	}
	if c == '-' {
		p.pos++
		v, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		return -v, nil
	}
	return p.parsePower()
}

func (p *parser) parsePower() (float64, error) {
	base, err := p.parsePostfix()
	if err != nil {
		return 0, err
	}
	if p.peek() == '^' {
		p.pos++
		exp, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		return math.Pow(base, exp), nil
	}
	return base, nil
}

func (p *parser) parsePostfix() (float64, error) {
	v, err := p.parsePrimary()
	if err != nil {
		return 0, err
	}
	for p.peek() == '%' {
		p.pos++
		v /= 100
	}
	return v, nil
}

var functions = map[string]func(float64) float64{
	"sqrt":  math.Sqrt,
	"sin":   math.Sin,
	"cos":   math.Cos,
	"tan":   math.Tan,
	"asin":  math.Asin,
	"acos":  math.Acos,
	"atan":  math.Atan,
	"abs":   math.Abs,
	"ln":    math.Log,
	"log":   math.Log10,
	"log2":  math.Log2,
	"round": math.Round,
	"floor": math.Floor,
	"ceil":  math.Ceil,
	"exp":   math.Exp,
}

var constants = map[string]float64{
	"pi":  math.Pi,
	"e":   math.E,
	"tau": 2 * math.Pi,
}

func (p *parser) parsePrimary() (float64, error) {
	c := p.peek()
	if c == 0 {
		return 0, errParse
	}
	if c == '(' {
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		if p.peek() != ')' {
			return 0, errParse
		}
		p.pos++
		return v, nil
	}
	if (c >= '0' && c <= '9') || c == '.' {
		return p.parseNumber()
	}
	if unicode.IsLetter(rune(c)) {
		start := p.pos
		for p.pos < len(p.s) {
			ch := rune(p.s[p.pos])
			if !unicode.IsLetter(ch) && !unicode.IsDigit(ch) && ch != '_' {
				break
			}
			p.pos++
		}
		name := strings.ToLower(p.s[start:p.pos])
		if p.peek() == '(' {
			fn, ok := functions[name]
			if !ok {
				return 0, errParse
			}
			p.pos++
			arg, err := p.parseExpr()
			if err != nil {
				return 0, err
			}
			if p.peek() != ')' {
				return 0, errParse
			}
			p.pos++
			return fn(arg), nil
		}
		if v, ok := constants[name]; ok {
			return v, nil
		}
		return 0, errParse
	}
	return 0, errParse
}

func (p *parser) parseNumber() (float64, error) {
	start := p.pos
	for p.pos < len(p.s) && ((p.s[p.pos] >= '0' && p.s[p.pos] <= '9') || p.s[p.pos] == '.') {
		p.pos++
	}
	// Optional scientific notation: 1e3, 2.5E-4. Leave bare 'e' (the constant)
	// alone.
	if p.pos < len(p.s) && (p.s[p.pos] == 'e' || p.s[p.pos] == 'E') {
		j := p.pos + 1
		if j < len(p.s) && (p.s[j] == '+' || p.s[j] == '-') {
			j++
		}
		if j < len(p.s) && p.s[j] >= '0' && p.s[j] <= '9' {
			p.pos = j
			for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
				p.pos++
			}
		}
	}
	raw := p.s[start:p.pos]
	if raw == "" || raw == "." {
		return 0, errParse
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, errParse
	}
	return v, nil
}
