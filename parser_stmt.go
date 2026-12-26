package main

// maxTokens bounds parser recursion on hostile input.
const maxTokens = 100_000

// parse turns source text into a list of statements.
func parse(src string) (prog []Node, err error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			err = e
		}
	}()
	if len(toks) > maxTokens {
		return nil, errf("program too large")
	}
	p := &parser{toks: toks}
	for p.separators(); p.peek().Kind != EOF; p.separators() {
		prog = append(prog, p.statement())
		if k := p.peek().Kind; k != NEWLINE && k != EOF && !p.is(";") {
			p.fail("unexpected " + p.peek().Text)
		}
	}
	return prog, nil
}

func (p *parser) separators() {
	for p.peek().Kind == NEWLINE || p.is(";") {
		p.next()
	}
}

func (p *parser) statement() Node {
	t := p.peek()
	if t.Text == "use" && t.Kind == IDENT && p.peekAt(1).Kind == STRING {
		p.next()
		return &Use{base{t.Pos}, p.next().Text}
	}
	if t.Kind == IDENT && !keywords[t.Text] {
		if p.peekAt(1).Text == "=" {
			p.next()
			p.next()
			return &Assign{base{t.Pos}, t.Text, p.pipeline()}
		}
		if p.isDefinition() {
			return p.definition()
		}
	}
	return p.pipeline()
}

// isDefinition looks ahead for "name(a, b) =".
func (p *parser) isDefinition() bool {
	if p.peekAt(1).Text != "(" || p.peekAt(1).Space {
		return false
	}
	for n := 2; ; n++ {
		t := p.peekAt(n)
		if t.Text == ")" {
			return p.peekAt(n+1).Text == "="
		}
		if t.Kind != IDENT && t.Text != "," {
			return false
		}
	}
}

func (p *parser) definition() Node {
	t := p.next()
	f := &Func{Name: t.Text}
	p.expect("(")
	for !p.accept(")") {
		f.Params = append(f.Params, p.name())
		if !p.is(")") {
			p.expect(",")
		}
	}
	p.expect("=")
	if p.peek().Kind != NEWLINE {
		f.Body = []Node{p.pipeline()}
		return &Define{base{t.Pos}, f}
	}
	// Indented block: every following line that starts right of the name.
	for p.peek().Kind == NEWLINE && p.peekAt(1).Pos.Col > t.Pos.Col && p.peekAt(1).Kind != EOF {
		p.next()
		f.Body = append(f.Body, p.statement())
		for p.accept(";") {
			f.Body = append(f.Body, p.statement())
		}
	}
	if len(f.Body) == 0 {
		p.fail("function body is empty")
	}
	return &Define{base{t.Pos}, f}
}
