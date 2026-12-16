//go:build integration

// Package integration boots the real, published hush-hush server image and
// proves internal/client's actual HTTP calls work against it - the layer
// none of internal/cli's or internal/client's own tests reach, since those
// exercise internal/testserver's hand-written fake rather than the real
// server binary someone actually deploys (rules/go-test.md: "The
// container/integration layer uses testcontainers-go"). Gated behind a
// build tag and its own CI job, the same shape hush-hush's own
// integration/container_test.go uses for its server-side equivalent -
// adapted here to pull the published ghcr.io/alrayyes/hush-hush image
// rather than building from a Dockerfile this repo doesn't own.
package integration

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"github.com/alrayyes/hush-hush-cli/internal/cli"
	"github.com/alrayyes/hush-hush-cli/internal/client"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// containerServer and containerToken are set once by TestMain - the image
// pull and startup cost is paid once per run, shared by every test in this
// package, rather than each paying it separately.
var (
	containerServer string
	containerToken  string
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "ghcr.io/alrayyes/hush-hush:latest",
			ExposedPorts: []string{"8080/tcp"},
			// A real file under the image's own baked-in, already-writable
			// /data, not :memory: - the token issued below runs as a
			// separate exec into this same container, which would get its
			// own, disconnected in-memory database otherwise.
			Env: map[string]string{
				"DB_PATH": "/data/hush-hush.db",
			},
			WaitingFor: wait.ForHTTP("/healthz").WithStartupTimeout(2 * time.Minute),
		},
		Started: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	containerServer, err = container.Endpoint(ctx, "http")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	execCode, reader, err := container.Exec(ctx,
		[]string{"/hush-hush", "token", "issue", "--description", "hush-hush-cli integration test"})
	if err != nil {
		fmt.Fprintln(os.Stderr, "issue token:", err)
		os.Exit(1)
	}

	issueOut, err := io.ReadAll(reader)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read token issue output:", err)
		os.Exit(1)
	}

	if execCode != 0 {
		fmt.Fprintln(os.Stderr, "token issue exited nonzero:", string(issueOut))
		os.Exit(1)
	}

	var ok bool
	containerToken, ok = parseIssuedToken(string(issueOut))
	if !ok {
		fmt.Fprintln(os.Stderr, "could not find issued token in output:", string(issueOut))
		os.Exit(1)
	}

	exitCode := m.Run()

	if err := container.Terminate(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	os.Exit(exitCode)
}

// parseIssuedToken pulls the plaintext out of `hush-hush token issue`'s
// "token: <value>" line - the only machine-readable thing about that
// output, which is meant for a human running the command by hand.
func parseIssuedToken(output string) (token string, ok bool) {
	for _, line := range strings.Split(output, "\n") {
		if after, found := strings.CutPrefix(line, "token: "); found {
			return after, true
		}
	}

	return "", false
}

// TestContainerInjectGetUpdateDeleteRoundTrip drives internal/cli's actual
// functions - the same call chain the built binary makes - through the
// real hush-hush-go SDK against the real server, proving the whole client
// stack (age sealing, HTTP transport, error mapping) rather than just the
// server's own contract the way hush-hush's equivalent test does.
func TestContainerInjectGetUpdateDeleteRoundTrip(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	require.NoError(t, err)

	writeCfg := cli.Config{Server: containerServer, Token: containerToken}
	// GET /objects/{slug} now requires a credential too
	// (alrayyes/hush-hush#446) - the write token already satisfies that,
	// same as it does for write operations.
	readCfg := cli.Config{Server: containerServer, Token: containerToken}

	value := []byte("container-integration-test-value")
	require.NoError(t, cli.Inject(t.Context(), writeCfg, "hush_hush_cli_integration_test", value,
		[]string{identity.Recipient().String()}, nil, "container integration test"))

	plaintext, err := cli.Get(t.Context(), readCfg, "hush_hush_cli_integration_test", []string{identity.String()})
	require.NoError(t, err)
	require.Equal(t, value, plaintext)

	newValue := []byte("updated-container-integration-test-value")
	require.NoError(t, cli.Update(t.Context(), writeCfg, "hush_hush_cli_integration_test", newValue,
		[]string{identity.Recipient().String()}))

	updated, err := cli.Get(t.Context(), readCfg, "hush_hush_cli_integration_test", []string{identity.String()})
	require.NoError(t, err)
	require.Equal(t, newValue, updated)

	require.NoError(t, cli.Delete(t.Context(), writeCfg, "hush_hush_cli_integration_test"))

	_, err = cli.Get(t.Context(), readCfg, "hush_hush_cli_integration_test", []string{identity.String()})
	require.ErrorIs(t, err, client.ErrNotFound)
}

// TestContainerListReturnsInjectedObjects proves List's real-server round
// trip - internal/testserver's fake is what the rest of this repo's tests
// exercise, this is the check on the fake's own fidelity for the endpoint
// hush-hush#188/#189 added.
func TestContainerListReturnsInjectedObjects(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	require.NoError(t, err)

	writeCfg := cli.Config{Server: containerServer, Token: containerToken}

	require.NoError(t, cli.Inject(t.Context(), writeCfg, "hush_hush_cli_integration_test_list", []byte("v"),
		[]string{identity.Recipient().String()}, []string{"homelab/vps-docker"}, "list integration test"))
	t.Cleanup(func() {
		_ = cli.Delete(t.Context(), writeCfg, "hush_hush_cli_integration_test_list")
	})

	objects, err := cli.List(t.Context(), writeCfg, client.ListFilter{})
	require.NoError(t, err)

	var found bool
	for _, obj := range objects {
		if obj.Slug != "hush_hush_cli_integration_test_list" {
			continue
		}

		found = true
		require.Equal(t, []string{"homelab/vps-docker"}, obj.UsedBy)
		require.Equal(t, "list integration test", obj.Description)
	}
	require.True(t, found, "injected object not present in list")
}

// TestContainerEditChangesMetadataAndRenames proves internal/testserver's
// PATCH /objects/{slug} fake agrees with the real server: description and
// tags change, the sealed value does not, a rename moves the name, and a
// rename onto a taken name is refused.
func TestContainerEditChangesMetadataAndRenames(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	require.NoError(t, err)

	cfg := cli.Config{Server: containerServer, Token: containerToken}
	recipients := []string{identity.Recipient().String()}
	value := []byte("edit-integration-value")

	for _, slug := range []string{"hush_hush_cli_edit_a", "hush_hush_cli_edit_b", "hush_hush_cli_edit_renamed"} {
		t.Cleanup(func() { _ = cli.Delete(t.Context(), cfg, slug) })
	}

	require.NoError(t, cli.Inject(t.Context(), cfg, "hush_hush_cli_edit_a", value, recipients, nil, "typo"))
	require.NoError(t, cli.Inject(t.Context(), cfg, "hush_hush_cli_edit_b", value, recipients, nil, ""))

	require.NoError(t, cli.Edit(t.Context(), cfg, "hush_hush_cli_edit_a",
		cli.WithDescription("fixed"), cli.WithTags([]string{"prod"})))

	err = cli.Edit(t.Context(), cfg, "hush_hush_cli_edit_a", cli.WithSlug("hush_hush_cli_edit_b"))
	require.Error(t, err, "a rename onto a taken name is refused")

	require.NoError(t, cli.Edit(t.Context(), cfg, "hush_hush_cli_edit_a", cli.WithSlug("hush_hush_cli_edit_renamed")))

	plaintext, err := cli.Get(t.Context(), cfg, "hush_hush_cli_edit_renamed", []string{identity.String()})
	require.NoError(t, err)
	require.Equal(t, value, plaintext, "editing never touches the sealed value")

	objects, err := cli.List(t.Context(), cfg, client.ListFilter{})
	require.NoError(t, err)

	for _, obj := range objects {
		if obj.Slug == "hush_hush_cli_edit_renamed" {
			require.Equal(t, "fixed", obj.Description)
			require.Equal(t, []string{"prod"}, obj.Tags)
		}
	}
}

// TestContainerAuditLogReturnsRecordedEntries proves internal/testserver's
// hand-written /audit-log fake matches the real server's actual response
// shape and object_id filtering - the fake's own logic (the ObjectId
// pattern check, exact-match filtering, from/to bounds) was written
// against api/openapi.yaml read directly, not against the real server, so
// this is what actually proves it agrees.
func TestContainerAuditLogReturnsRecordedEntries(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	require.NoError(t, err)

	writeCfg := cli.Config{Server: containerServer, Token: containerToken}
	// GET /objects/{slug} now requires a credential too
	// (alrayyes/hush-hush#446) - the write token already satisfies that,
	// same as it does for write operations.
	readCfg := cli.Config{Server: containerServer, Token: containerToken}

	const objectID = "hush_hush_cli_integration_test_audit_log"

	require.NoError(t, cli.Inject(t.Context(), writeCfg, objectID, []byte("v"),
		[]string{identity.Recipient().String()}, nil, "audit log integration test"))
	t.Cleanup(func() {
		_ = cli.Delete(t.Context(), writeCfg, objectID)
	})

	_, err = cli.Get(t.Context(), readCfg, objectID, []string{identity.String()})
	require.NoError(t, err)

	oid := objectID
	entries, err := cli.AuditLog(t.Context(), readCfg, client.AuditLogFilter{ObjectID: &oid})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(entries), 2, "expected at least the create and read to be recorded")

	var sawCreate, sawRead bool

	for _, e := range entries {
		require.Equal(t, objectID, e.ObjectID)
		require.NotZero(t, e.ID)
		require.NotEmpty(t, e.IP)

		switch e.Action {
		case "create":
			sawCreate = true
		case "read":
			sawRead = true
		}
	}

	require.True(t, sawCreate, "expected a create entry")
	require.True(t, sawRead, "expected a read entry")

	newest, err := cli.AuditLog(t.Context(), readCfg, client.AuditLogFilter{ObjectID: &oid, Order: "desc", Limit: new(1)})
	require.NoError(t, err)
	require.Len(t, newest, 1)
	require.Equal(t, entries[len(entries)-1].ID, newest[0].ID)

	byAction, err := cli.AuditLog(t.Context(), readCfg, client.AuditLogFilter{ObjectID: &oid, Sort: "action"})
	require.NoError(t, err)
	require.Len(t, byAction, len(entries))
	require.Equal(t, "create", byAction[0].Action)

	notReads, err := cli.AuditLog(t.Context(), readCfg, client.AuditLogFilter{ObjectID: &oid, NotAction: []string{"read"}})
	require.NoError(t, err)
	require.NotEmpty(t, notReads)

	for _, e := range notReads {
		require.NotEqual(t, "read", e.Action)
	}

	onlyCreates, err := cli.AuditLog(t.Context(), readCfg, client.AuditLogFilter{ObjectID: &oid, Action: []string{"create"}})
	require.NoError(t, err)
	require.NotEmpty(t, onlyCreates)

	for _, e := range onlyCreates {
		require.Equal(t, "create", e.Action)
	}

	contradiction, err := cli.AuditLog(t.Context(), readCfg,
		client.AuditLogFilter{ObjectID: &oid, Action: []string{"read"}, NotAction: []string{"read"}})
	require.NoError(t, err)
	require.Empty(t, contradiction, "one action in both filters is an empty result, not an error")

	combined, err := cli.AuditLog(t.Context(), readCfg,
		client.AuditLogFilter{ObjectID: &oid, Action: []string{"create", "read"}, NotAction: []string{"read"}})
	require.NoError(t, err)
	require.NotEmpty(t, combined)

	for _, e := range combined {
		require.Equal(t, "create", e.Action)
	}

	options, err := cli.AuditLogFilterOptions(t.Context(), readCfg)
	require.NoError(t, err)
	require.Contains(t, options.ObjectIDs, objectID)
	require.NotEmpty(t, options.Actors)
}

// TestContainerRejectsBadToken proves the real server's 401 semantics map
// through internal/client the same way internal/testserver's fake already
// does - the fake's fidelity is exactly the thing this package exists to
// check.
func TestContainerRejectsBadToken(t *testing.T) {
	identity, err := age.GenerateX25519Identity()
	require.NoError(t, err)

	cfg := cli.Config{Server: containerServer, Token: "wrong-token"}

	err = cli.Inject(t.Context(), cfg, "hush_hush_cli_integration_test_bad_token", []byte("v"),
		[]string{identity.Recipient().String()}, nil, "")
	require.ErrorIs(t, err, client.ErrUnauthorized)
}

// TestContainerReadyReportsOK proves the SDK's Ready call matches the real
// /readyz: unauthenticated, and 200 once the database answers.
func TestContainerReadyReportsOK(t *testing.T) {
	ready, err := cli.Ready(t.Context(), cli.Config{Server: containerServer})
	require.NoError(t, err)
	require.Equal(t, "ok", ready.Status)
}
