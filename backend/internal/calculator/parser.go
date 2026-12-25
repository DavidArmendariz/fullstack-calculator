package calculator

import "unicode/utf8"

type parser struct {
	lex      *lexer
	current  token
	depth    int
	maxDepth int
}

func Parse(expression string, limits Limits) (Node, error) {
	if n := utf8.RuneCountInString(expression); n > limits.MaxExpressionLength {
		return nil, newError(KindLimit, NoPosition, "expression has %d characters, the maximum is %d", n, limits.MaxExpressionLength)
	}
	p := &parser{lex: newLexer([]rune(expression), limits.MaxNumberDigits), maxDepth: limits.MaxDepth}
	if err := p.advance(); err != nil {
		return nil, err
	}
	if p.current.kind == tokenEOF {
		return nil, newError(KindSyntax, p.current.pos, "expression is empty")
	}
	node, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.current.kind != tokenEOF {
		return nil, p.unexpected()
	}
	return node, nil
}

func (p *parser) advance() error {
	tok, err := p.lex.next()
	if err != nil {
		return err
	}
	p.current = tok
	return nil
}

func (p *parser) unexpected() error {
	if p.current.kind == tokenEOF {
		return newError(KindSyntax, p.current.pos, "unexpected end of expression")
	}
	return newError(KindSyntax, p.current.pos, "unexpected %s", p.current.describe())
}

func (p *parser) enter(pos int) error {
	p.depth++
	if p.depth > p.maxDepth {
		return newError(KindLimit, pos, "expression is nested more than %d levels deep", p.maxDepth)
	}
	return nil
}

func (p *parser) leave() {
	p.depth--
}

func (p *parser) parseExpression() (Node, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.current.kind == tokenPlus || p.current.kind == tokenMinus {
		op, pos := OpAdd, p.current.pos
		if p.current.kind == tokenMinus {
			op = OpSub
		}
		if err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op, Left: left, Right: right, Position: pos}
	}
	return left, nil
}

func (p *parser) parseTerm() (Node, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		var op Op
		switch p.current.kind {
		case tokenStar:
			op = OpMul
		case tokenSlash:
			op = OpDiv
		case tokenPercent:
			op = OpPercent
		default:
			return left, nil
		}
		pos := p.current.pos
		if err := p.advance(); err != nil {
			return nil, err
		}
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: op, Left: left, Right: right, Position: pos}
	}
}

func (p *parser) parseUnary() (Node, error) {
	if p.current.kind != tokenMinus {
		return p.parsePower()
	}
	return p.parseNegation(p.parseUnary)
}

func (p *parser) parseNegation(operand func() (Node, error)) (Node, error) {
	pos := p.current.pos
	if err := p.enter(pos); err != nil {
		return nil, err
	}
	defer p.leave()
	if err := p.advance(); err != nil {
		return nil, err
	}
	node, err := operand()
	if err != nil {
		return nil, err
	}
	return &Negate{Operand: node, Position: pos}, nil
}

func (p *parser) parsePower() (Node, error) {
	base, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	if p.current.kind != tokenCaret {
		return base, nil
	}
	pos := p.current.pos
	if err := p.enter(pos); err != nil {
		return nil, err
	}
	defer p.leave()
	if err := p.advance(); err != nil {
		return nil, err
	}
	exponent, err := p.parseExponent()
	if err != nil {
		return nil, err
	}
	return &Binary{Op: OpPow, Left: base, Right: exponent, Position: pos}, nil
}

func (p *parser) parseExponent() (Node, error) {
	if p.current.kind == tokenMinus {
		return p.parseNegation(p.parseExponent)
	}
	return p.parsePower()
}

func (p *parser) parsePrimary() (Node, error) {
	switch p.current.kind {
	case tokenNumber:
		tok := p.current
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &Number{Value: tok.value, Text: tok.text, Position: tok.pos}, nil
	case tokenLParen:
		return p.parseGroup()
	case tokenSqrt:
		pos := p.current.pos
		if err := p.advance(); err != nil {
			return nil, err
		}
		if p.current.kind != tokenLParen {
			return nil, newError(KindSyntax, p.current.pos, "expected '(' after sqrt")
		}
		arg, err := p.parseGroup()
		if err != nil {
			return nil, err
		}
		return &Sqrt{Arg: arg, Position: pos}, nil
	default:
		return nil, p.unexpected()
	}
}

func (p *parser) parseGroup() (Node, error) {
	open := p.current.pos
	if err := p.enter(open); err != nil {
		return nil, err
	}
	defer p.leave()
	if err := p.advance(); err != nil {
		return nil, err
	}
	if p.current.kind == tokenRParen {
		return nil, newError(KindSyntax, p.current.pos, "empty parentheses")
	}
	inner, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.current.kind != tokenRParen {
		if p.current.kind == tokenEOF {
			return nil, newError(KindSyntax, p.current.pos, "missing ')' for '(' at position %d", open)
		}
		return nil, p.unexpected()
	}
	if err := p.advance(); err != nil {
		return nil, err
	}
	return inner, nil
}
