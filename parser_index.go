package main

func init() {
	parseIndex = func(p *parser, x Node) Node {
		t := p.next() // "["
		n := &Index{base: base{t.Pos}, X: x}
		for {
			if p.is("+") {
				p.next()
				n.Relative = true
				n.Items = append(n.Items, p.expr())
			} else {
				if p.is("-") {
					n.Relative = true
				}
				n.Items = append(n.Items, p.expr())
			}
			if !p.accept(",") {
				break
			}
		}
		p.expect("]")
		return n
	}
}
