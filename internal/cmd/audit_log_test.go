package cmd_test

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/alrayyes/hush-hush-cli/internal/testserver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuditLogHelpListsEveryFlag(t *testing.T) {
	t.Parallel()

	sub, _, err := newBareRoot(t).Find([]string{"audit-log"})
	require.NoError(t, err)

	for _, name := range []string{"object", "actor", "caller", "since", "until", "format", "limit", "sort", "order", "action", "not-action"} {
		assert.NotNil(t, sub.Flags().Lookup(name), "expected a --%s flag", name)
	}
}

func TestAuditLogRejectsAnUnknownFormatBeforeAnyRequest(t *testing.T) {
	t.Parallel()

	root := newRoot(t, "http://127.0.0.1:1", "a-token") // unreachable - a request here would fail differently
	root.SetArgs([]string{"audit-log", "--format", "xml"})

	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "table or json")
}

func TestAuditLogRejectsAMalformedSinceBeforeAnyRequest(t *testing.T) {
	t.Parallel()

	root := newRoot(t, "http://127.0.0.1:1", "a-token") // unreachable - a request here would fail differently
	root.SetArgs([]string{"audit-log", "--since", "not-a-date"})

	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--since")
}

func TestAuditLogNoFiltersReturnsEverything(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: "secret-1", Action: "read", IP: "10.0.0.1"})
	store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: "secret-2", Action: "create", IP: "10.0.0.2"})

	root := newRoot(t, srv.URL, token)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"audit-log", "--format", "json"})

	require.NoError(t, root.Execute())

	var got []struct {
		ObjectID string `json:"object_id"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	require.Len(t, got, 2)
}

func TestAuditLogLimitBelowTheMatchingCountPrintsOnlyThatMany(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	for range 5 {
		store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: "secret-1", Action: "read", IP: "10.0.0.1"})
	}

	root := newRoot(t, srv.URL, token)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"audit-log", "--format", "json", "--limit", "3"})

	require.NoError(t, root.Execute())

	var got []struct{}
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	require.Len(t, got, 3)
}

func TestAuditLogLimitAtOrAboveTheMatchingCountPrintsEveryEntry(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	for range 3 {
		store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: "secret-1", Action: "read", IP: "10.0.0.1"})
	}

	root := newRoot(t, srv.URL, token)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"audit-log", "--format", "json", "--limit", "10"})

	require.NoError(t, root.Execute())

	var got []struct{}
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	require.Len(t, got, 3)
}

func TestAuditLogTableFormatShowsADashForANilCaller(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: "secret-1", Action: "read", IP: "10.0.0.1"})

	root := newRoot(t, srv.URL, token)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"audit-log"})

	require.NoError(t, root.Execute())

	// The CALLER column (between OBJECT ID and IP) should be a bare "-"
	// placeholder for a nil caller, not blank or "<nil>".
	row := regexp.MustCompile(`read\s+secret-1\s+-\s+10\.0\.0\.1`)
	assert.Regexp(t, row, out.String())
}

func TestAuditLogFailsFastWithNoTokenConfigured(t *testing.T) {
	t.Parallel()

	root := newRoot(t, "http://127.0.0.1:1", "") // unreachable - a request here would fail differently
	root.SetArgs([]string{"audit-log"})

	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no token configured")
}

func TestAuditLogRefusesAConsumerTokenAlone(t *testing.T) {
	t.Setenv("HUSH_HUSH_CONSUMER_TOKEN", "a-consumer-token")

	root := newRoot(t, "http://127.0.0.1:1", "") // unreachable - a request here would fail differently
	root.SetArgs([]string{"audit-log"})

	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no token configured")
}

func TestAuditLogOrderDescWithALimitPrintsTheNewestEntries(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: id, Action: "read", IP: "10.0.0.1"})
	}

	assert.Equal(t, []string{"e", "d", "c"}, auditedObjects(t, srv.URL, token, "--order", "desc", "--limit", "3"))
}

func TestAuditLogSortReachesTheServer(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)
	seed := []struct{ object, action, actorType, actorID string }{
		{"b", "update", "token", "t1"},
		{"c", "create", "session", "admin"},
		{"a", "read", "consumer_token", "c1"},
	}
	for _, s := range seed {
		store.RecordAuditEntry(testserver.AuditLogEntry{
			ObjectID: s.object, Action: s.action, IP: "10.0.0.1", ActorType: &s.actorType, ActorID: &s.actorID,
		})
	}

	assert.Equal(t, []string{"a", "b", "c"}, auditedObjects(t, srv.URL, token, "--sort", "object_id"))
	assert.Equal(t, []string{"c", "a", "b"}, auditedObjects(t, srv.URL, token, "--sort", "action"))
	// admin, consumer-token:c1, token:t1
	assert.Equal(t, []string{"c", "a", "b"}, auditedObjects(t, srv.URL, token, "--sort", "actor"))
	assert.Equal(t, []string{"b", "a", "c"}, auditedObjects(t, srv.URL, token, "--sort", "actor", "--order", "desc"))
}

func TestAuditLogRefusesAnUnknownSortOrOrderBeforeAnyRequest(t *testing.T) {
	t.Parallel()

	for flag, value := range map[string]string{"--sort": "timestamp", "--order": "newest"} {
		root := newRoot(t, "http://127.0.0.1:1", "a-token") // unreachable - a request here would fail differently
		root.SetArgs([]string{"audit-log", flag, value})

		err := root.Execute()
		require.Error(t, err)
		assert.Contains(t, err.Error(), flag)
		assert.Contains(t, err.Error(), value)
	}
}

// auditedObjects runs audit-log with args and returns the object ids it
// printed, in order.
func auditedObjects(t *testing.T, server, token string, args ...string) []string {
	t.Helper()

	root := newRoot(t, server, token)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(append([]string{"audit-log", "--format", "json"}, args...))
	require.NoError(t, root.Execute())

	var got []struct {
		ObjectID string `json:"object_id"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))

	ids := make([]string, 0, len(got))
	for _, e := range got {
		ids = append(ids, e.ObjectID)
	}

	return ids
}

func TestAuditLogFiltersPrintsAllThreeLists(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)
	seedFilterOptions(store)

	root := newRoot(t, srv.URL, token)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"audit-log", "filters"})
	require.NoError(t, root.Execute())

	assert.Regexp(t,
		`(?s)^ACTORS\nVALUE +LABEL\nt1 +token:t1\n\nCALLERS\nhomelab/vps-docker\n\nOBJECT IDS\nsecret-1\nsecret-2\n$`,
		out.String())
}

func TestAuditLogFiltersJSONPrintsTheObject(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)
	seedFilterOptions(store)

	root := newRoot(t, srv.URL, token)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"audit-log", "filters", "--format", "json"})
	require.NoError(t, root.Execute())

	assert.JSONEq(t, `{
		"object_ids": ["secret-1", "secret-2"],
		"actors": [{"value": "t1", "label": "token:t1"}],
		"callers": ["homelab/vps-docker"]
	}`, out.String())
}

func TestAuditLogFiltersJSONOfAnEmptyLogPrintsEmptyArrays(t *testing.T) {
	t.Parallel()

	srv, _, token := testserver.New(t)

	root := newRoot(t, srv.URL, token)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"audit-log", "filters", "--format", "json"})
	require.NoError(t, root.Execute())

	assert.JSONEq(t, `{"object_ids": [], "actors": [], "callers": []}`, out.String())
}

func TestAuditLogFiltersRejectsAnUnknownFormatBeforeAnyRequest(t *testing.T) {
	t.Parallel()

	root := newRoot(t, "http://127.0.0.1:1", "a-token") // unreachable - a request here would fail differently
	root.SetArgs([]string{"audit-log", "filters", "--format", "xml"})

	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "table or json")
}

func TestAuditLogFiltersRefusesAConsumerTokenAlone(t *testing.T) {
	t.Setenv("HUSH_HUSH_CONSUMER_TOKEN", "a-consumer-token")

	root := newRoot(t, "http://127.0.0.1:1", "") // unreachable - a request here would fail differently
	root.SetArgs([]string{"audit-log", "filters"})

	err := root.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no token configured")
}

func seedFilterOptions(store *testserver.Store) {
	caller, actorType, actorID := "homelab/vps-docker", "token", "t1"
	for _, id := range []string{"secret-2", "secret-1", "secret-2"} {
		store.RecordAuditEntry(testserver.AuditLogEntry{
			ObjectID: id, Action: "read", IP: "10.0.0.1",
			Caller: &caller, ActorType: &actorType, ActorID: &actorID,
		})
	}
}

func seedAuditActions(t *testing.T) (string, string) {
	t.Helper()

	srv, store, token := testserver.New(t)

	for _, e := range []struct{ object, action string }{
		{"a", "create"}, {"b", "read"}, {"c", "update"}, {"d", "delete"}, {"e", "read"},
	} {
		store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: e.object, Action: e.action, IP: "10.0.0.1"})
	}

	return srv.URL, token
}

func TestAuditLogActionKeepsOnlyTheNamedActions(t *testing.T) {
	t.Parallel()

	url, token := seedAuditActions(t)

	assert.Equal(t, []string{"a", "c"}, auditedObjects(t, url, token, "--action", "create", "--action", "update"))
}

func TestAuditLogNotActionDropsTheNamedActions(t *testing.T) {
	t.Parallel()

	url, token := seedAuditActions(t)

	assert.Equal(t, []string{"a", "c", "d"}, auditedObjects(t, url, token, "--not-action", "read"))
}

func TestAuditLogActionAndNotActionCombine(t *testing.T) {
	t.Parallel()

	url, token := seedAuditActions(t)

	assert.Equal(t, []string{"a", "c"},
		auditedObjects(t, url, token, "--action", "create", "--action", "update", "--action", "read", "--not-action", "read"))
	assert.Empty(t, auditedObjects(t, url, token, "--action", "read", "--not-action", "read"),
		"naming one action in both is an empty result, not an error")
}

func TestAuditLogActionTakesACommaSeparatedList(t *testing.T) {
	t.Parallel()

	url, token := seedAuditActions(t)

	assert.Equal(t, []string{"a", "c"}, auditedObjects(t, url, token, "--action", "create,update"))
}

func TestAuditLogRefusesAnUnknownActionWithTheServersReason(t *testing.T) {
	t.Parallel()

	url, token := seedAuditActions(t)

	root := newRoot(t, url, token)
	root.SetArgs([]string{"audit-log", "--action", "explode"})

	err := root.Execute()
	require.Error(t, err)
	assert.ErrorContains(t, err, "400")
}

func TestAuditLogRefusesMoreThanTwentyActions(t *testing.T) {
	t.Parallel()

	url, token := seedAuditActions(t)

	root := newRoot(t, url, token)
	root.SetArgs([]string{"audit-log", "--not-action", strings.TrimSuffix(strings.Repeat("read,", 21), ",")})

	err := root.Execute()
	require.Error(t, err)
	assert.ErrorContains(t, err, "400")
}
