package askit_test

import "github.com/neatplatform/craft/askit"

func ExampleAsk() {
	asker := askit.NewTerminalAsker()

	info := struct {
		Name  string `ask:"any, your full name"`
		Email string `ask:"email, your email address"`
		Token string `ask:"secret, your access token"`
	}{}

	if err := askit.Ask(&info, asker); err != nil {
		panic(err)
	}
}
