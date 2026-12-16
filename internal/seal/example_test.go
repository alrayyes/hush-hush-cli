package seal_test

import (
	"fmt"

	"filippo.io/age"
	"github.com/alrayyes/hush-hush-cli/internal/seal"
)

// Sealing to a public key lets only the holder of its private key read the
// value back.
func ExampleSeal() {
	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		fmt.Println(err)

		return
	}

	sealed, err := seal.Seal([]byte("hunter2"), []string{identity.Recipient().String()})
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := seal.Unseal(sealed, []string{identity.String()})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(value))
	// Output: hunter2
}
