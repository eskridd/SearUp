package server

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var mathExpr = regexp.MustCompile(`^[\d\s\+\-\*\/\(\)\.\%^]+$`)

func instantAnswer(query string) (string, bool) {
	q := strings.TrimSpace(query)
	lower := strings.ToLower(q)
	if strings.HasPrefix(lower, "md5 ") {
		h := md5.Sum([]byte(strings.TrimSpace(q[4:])))
		return hex.EncodeToString(h[:]), true
	}
	if strings.HasPrefix(lower, "sha256 ") {
		h := sha256.Sum256([]byte(strings.TrimSpace(q[7:])))
		return hex.EncodeToString(h[:]), true
	}
	if !mathExpr.MatchString(q) {
		return "", false
	}
	val, err := evalExpr(q)
	if err != nil {
		return "", false
	}
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return "", false
	}
	return fmt.Sprintf("%g", val), true
}

type parser struct {
	s   string
	pos int
}

func evalExpr(s string) (float64, error) {
	p := &parser{s: s}
	v, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	if p.pos != len(p.s) {
		return 0, fmt.Errorf("unexpected trailing input")
	}
	return v, nil
}

func (p *parser) parseExpr() (float64, error) {
	v, err := p.parseTerm()
	if err != nil {
		return 0, err
	}
	for {
		p.skipSpaces()
		if p.pos >= len(p.s) {
			break
		}
		c := p.s[p.pos]
		if c == '+' {
			p.pos++
			t, err := p.parseTerm()
			if err != nil {
				return 0, err
			}
			v += t
		} else if c == '-' {
			p.pos++
			t, err := p.parseTerm()
			if err != nil {
				return 0, err
			}
			v -= t
		} else {
			break
		}
	}
	return v, nil
}

func (p *parser) parseTerm() (float64, error) {
	v, err := p.parseFactor()
	if err != nil {
		return 0, err
	}
	for {
		p.skipSpaces()
		if p.pos >= len(p.s) {
			break
		}
		c := p.s[p.pos]
		if c == '*' {
			p.pos++
			f, err := p.parseFactor()
			if err != nil {
				return 0, err
			}
			v *= f
		} else if c == '/' {
			p.pos++
			f, err := p.parseFactor()
			if err != nil {
				return 0, err
			}
			if f == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			v /= f
		} else if c == '%' {
			p.pos++
			f, err := p.parseFactor()
			if err != nil {
				return 0, err
			}
			v = math.Mod(v, f)
		} else {
			break
		}
	}
	return v, nil
}

func (p *parser) parseFactor() (float64, error) {
	p.skipSpaces()
	if p.pos >= len(p.s) {
		return 0, fmt.Errorf("unexpected end")
	}
	c := p.s[p.pos]
	if c == '(' {
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		p.skipSpaces()
		if p.pos >= len(p.s) || p.s[p.pos] != ')' {
			return 0, fmt.Errorf("missing closing paren")
		}
		p.pos++
		return v, nil
	}
	if c == '-' {
		p.pos++
		v, err := p.parseFactor()
		if err != nil {
			return 0, err
		}
		return -v, nil
	}
	if c == '+' {
		p.pos++
		return p.parseFactor()
	}
	start := p.pos
	for p.pos < len(p.s) {
		ch := p.s[p.pos]
		if (ch >= '0' && ch <= '9') || ch == '.' {
			p.pos++
		} else {
			break
		}
	}
	if p.pos == start {
		return 0, fmt.Errorf("expected number")
	}
	v, err := strconv.ParseFloat(p.s[start:p.pos], 64)
	if err != nil {
		return 0, err
	}
	return v, nil
}

func (p *parser) skipSpaces() {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t') {
		p.pos++
	}
}
