package render_test

import (
	"fmt"
	"os"

	"github.com/alrayyes/hush-hush-cli/internal/client"
	"github.com/alrayyes/hush-hush-cli/internal/render"
)

func ExampleHealthText() {
	label := "staging"

	if err := render.HealthText(os.Stdout, client.Health{Status: "ok", Environment: &label}); err != nil {
		fmt.Println(err)
	}
	// Output:
	// status: ok
	// environment: staging
}

func ExampleUsedByLines() {
	if err := render.UsedByLines(os.Stdout, []string{"ci", "deploy"}); err != nil {
		fmt.Println(err)
	}
	// Output:
	// ci
	// deploy
}

func ExampleIdentityLine_unregistered() {
	if err := render.IdentityLine(os.Stdout, client.OwnerIdentity{}); err != nil {
		fmt.Println(err)
	}
	// Output:
	// no owner identity registered
}
