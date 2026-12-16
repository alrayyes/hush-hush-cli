package cliconfig_test

import (
	"fmt"

	"github.com/alrayyes/hush-hush-cli/internal/cliconfig"
)

// A command wins over the literal, and its trimmed stdout is the secret.
func ExampleResolveSecret() {
	secret, err := cliconfig.ResolveSecret("literal-token", "echo from-the-command")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(secret)
	// Output: from-the-command
}

// With no file, no environment and a terminal, the starter is written only
// once the user confirms.
func ExampleShouldWriteStarter() {
	fmt.Println(cliconfig.ShouldWriteStarter(false, false, false, true, true))
	fmt.Println(cliconfig.ShouldWriteStarter(false, false, false, true, false))
	fmt.Println(cliconfig.ShouldWriteStarter(true, false, true, true, true))
	// Output:
	// true
	// false
	// false
}
