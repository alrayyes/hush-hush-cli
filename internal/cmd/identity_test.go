package cmd_test

import (
	"bytes"
	"testing"

	"github.com/alrayyes/hush-hush-cli/internal/testserver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentity(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		key  string
		args []string
		want string
	}{
		"prints the key":         {key: "age1owner", want: "age1owner\n"},
		"prints the object":      {key: "age1owner", args: []string{"--json"}, want: "{\"public_key\":\"age1owner\"}\n"},
		"says there is no owner": {want: "no owner identity registered\n"},
		"prints an empty object": {args: []string{"--json"}, want: "{}\n"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv, s, token := testserver.New(t)
			s.SetOwnerPublicKey(tt.key)

			root := newRoot(t, srv.URL, token)
			var out bytes.Buffer
			root.SetOut(&out)
			root.SetArgs(append([]string{"identity"}, tt.args...))

			require.NoError(t, root.Execute())
			assert.Equal(t, tt.want, out.String())
		})
	}
}
