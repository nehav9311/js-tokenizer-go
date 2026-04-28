package main

type Reader struct {
	input string
	pos   int
	ch    byte
}

func NewReader(input string) *Reader {
	r := &Reader{
		input: input,
	}

	r.advance()
	return r
}

func (r *Reader) advance() {
	if r.pos >= len(r.input) {
		r.ch = 0
		return
	}

	r.ch = r.input[r.pos]
	r.pos++
}

func (r *Reader) current() byte {
	return r.ch
}

func (r *Reader) atEnd() bool {
	return r.ch == 0
}
