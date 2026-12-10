package ui

type nopUI struct{}

// NewNop creates a nop user interface for testing purposes.
func NewNop() UI {
	return &nopUI{}
}

func (u *nopUI) Level() Level {
	return -1
}

func (u *nopUI) V(Level) UI {
	return u
}

func (u *nopUI) Style(Style) UI {
	return u
}

func (u *nopUI) Printf(string, ...any) {}
