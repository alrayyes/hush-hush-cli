package client_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alrayyes/hush-hush-cli/internal/client"
	"github.com/alrayyes/hush-hush-cli/internal/testserver"
	"github.com/stretchr/testify/require"
)

func TestConsumerPublicKeyReturnsTheRegisteredKey(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)
	require.NoError(t, store.AddConsumer(t.Context(), "homelab/vps-docker"))
	_, err := store.UpdateConsumer(t.Context(), "homelab/vps-docker", nil, new("age1abc"))
	require.NoError(t, err)

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	key, err := cl.ConsumerPublicKey(t.Context(), "homelab/vps-docker")
	require.NoError(t, err)
	require.Equal(t, "age1abc", key)
}

func TestConsumerPublicKeyWithNoRegisteredKeyFails(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)
	require.NoError(t, store.AddConsumer(t.Context(), "homelab/vps-docker"))

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	_, err = cl.ConsumerPublicKey(t.Context(), "homelab/vps-docker")
	require.ErrorIs(t, err, client.ErrConsumerNoPublicKey)
}

func TestConsumerPublicKeyForAnUnknownConsumerFails(t *testing.T) {
	t.Parallel()

	srv, _, token := testserver.New(t)

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	_, err = cl.ConsumerPublicKey(t.Context(), "unknown")
	require.ErrorIs(t, err, client.ErrConsumerNoPublicKey)
}

func TestAuthStatusReturnsTheServersBootstrappedValue(t *testing.T) {
	t.Parallel()

	srv, store, _ := testserver.New(t)
	store.SetBootstrapped(false)

	cl, err := client.New(srv.URL, "") // no token - unauthenticated by design
	require.NoError(t, err)

	status, err := cl.AuthStatus(t.Context())
	require.NoError(t, err)
	require.False(t, status.Bootstrapped)
}

func TestQueryAuditLogFiltersCombineWithAND(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	base := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)

	// Matches every filter below.
	store.RecordAuditEntry(testserver.AuditLogEntry{
		ObjectID: "secret-1", Action: "read", Caller: new("ci-runner"),
		ActorID: new("tok_abc"), IP: "10.0.0.1", Timestamp: base.Add(time.Hour),
	})
	// Wrong object.
	store.RecordAuditEntry(testserver.AuditLogEntry{
		ObjectID: "secret-2", Action: "read", Caller: new("ci-runner"),
		ActorID: new("tok_abc"), IP: "10.0.0.1", Timestamp: base.Add(time.Hour),
	})
	// Wrong caller.
	store.RecordAuditEntry(testserver.AuditLogEntry{
		ObjectID: "secret-1", Action: "read", Caller: new("other-caller"),
		ActorID: new("tok_abc"), IP: "10.0.0.1", Timestamp: base.Add(time.Hour),
	})
	// Wrong actor.
	store.RecordAuditEntry(testserver.AuditLogEntry{
		ObjectID: "secret-1", Action: "read", Caller: new("ci-runner"),
		ActorID: new("tok_xyz"), IP: "10.0.0.1", Timestamp: base.Add(time.Hour),
	})
	// Outside the since/until window.
	store.RecordAuditEntry(testserver.AuditLogEntry{
		ObjectID: "secret-1", Action: "read", Caller: new("ci-runner"),
		ActorID: new("tok_abc"), IP: "10.0.0.1", Timestamp: base.Add(-time.Hour),
	})

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	entries, err := cl.QueryAuditLog(t.Context(), client.AuditLogFilter{
		ObjectID: new("secret-1"),
		Caller:   new("ci-runner"),
		Token:    new("tok_abc"),
		Since:    new(base),
		Until:    new(base.Add(2 * time.Hour)),
	})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.Equal(t, "secret-1", entries[0].ObjectID)
}

func TestQueryAuditLogSinglePageReturnsAllMatchingEntries(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	for i := range 10 {
		store.RecordAuditEntry(testserver.AuditLogEntry{
			ObjectID: "secret-1", Action: "read", IP: "10.0.0.1",
			Timestamp: time.Now().Add(time.Duration(i) * time.Second),
		})
	}

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	entries, err := cl.QueryAuditLog(t.Context(), client.AuditLogFilter{})
	require.NoError(t, err)
	require.Len(t, entries, 10)
}

func TestQueryAuditLogPagesThroughEveryEntryInOrder(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	const total = 700 // more than the server's 500-per-page cap

	for i := range total {
		store.RecordAuditEntry(testserver.AuditLogEntry{
			ObjectID: "secret-1", Action: "read", IP: "10.0.0.1",
			Timestamp: time.Now().Add(time.Duration(i) * time.Millisecond),
		})
	}

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	entries, err := cl.QueryAuditLog(t.Context(), client.AuditLogFilter{})
	require.NoError(t, err)
	require.Len(t, entries, total)

	for i, e := range entries {
		require.Equal(t, int64(i+1), e.ID, "entries must come back oldest-first, in id order")
	}
}

func TestQueryAuditLogActionFilterAppliesToEveryPage(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	const reads = 600 // more than one 500-entry page of matches

	for i := range reads {
		store.RecordAuditEntry(testserver.AuditLogEntry{
			ObjectID: "secret-1", Action: "read", IP: "10.0.0.1",
			Timestamp: time.Now().Add(time.Duration(2*i) * time.Millisecond),
		})
		store.RecordAuditEntry(testserver.AuditLogEntry{
			ObjectID: "secret-1", Action: "update", IP: "10.0.0.1",
			Timestamp: time.Now().Add(time.Duration(2*i+1) * time.Millisecond),
		})
	}

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	t.Run("action", func(t *testing.T) {
		t.Parallel()

		entries, err := cl.QueryAuditLog(t.Context(), client.AuditLogFilter{Action: []string{"read"}})
		require.NoError(t, err)
		require.Len(t, entries, reads)
		require.Equal(t, "read", entries[len(entries)-1].Action)
	})

	t.Run("not action", func(t *testing.T) {
		t.Parallel()

		entries, err := cl.QueryAuditLog(t.Context(), client.AuditLogFilter{NotAction: []string{"read"}})
		require.NoError(t, err)
		require.Len(t, entries, reads)
		require.Equal(t, "update", entries[len(entries)-1].Action)
	})
}

func TestQueryAuditLogRespectsLimitAcrossPages(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)

	for i := range 700 {
		store.RecordAuditEntry(testserver.AuditLogEntry{
			ObjectID: "secret-1", Action: "read", IP: "10.0.0.1",
			Timestamp: time.Now().Add(time.Duration(i) * time.Millisecond),
		})
	}

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	entries, err := cl.QueryAuditLog(t.Context(), client.AuditLogFilter{Limit: new(600)})
	require.NoError(t, err)
	require.Len(t, entries, 600)
}

func TestQueryAuditLogUnexpectedStatusMapsToSentinel(t *testing.T) {
	t.Parallel()

	srv, _, token := testserver.New(t)

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	_, err = cl.QueryAuditLog(t.Context(), client.AuditLogFilter{ObjectID: new("Not_Valid!")})
	require.ErrorIs(t, err, client.ErrUnexpectedStatus)
}

func TestUpdateOfANameWithSeveralVariantsSaysToPassAnID(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"name has several variants; pass id to say which"}`))
	}))
	t.Cleanup(srv.Close)

	cl, err := client.New(srv.URL, "token")
	require.NoError(t, err)

	_, err = cl.Update(t.Context(), "RELEASE_TOKEN", []byte("v"), nil, nil, false)
	require.ErrorIs(t, err, client.ErrSeveralVariants)
	require.NotErrorIs(t, err, client.ErrAlreadyExists)
	require.ErrorContains(t, err, "several variants")
}

func TestPlainConflictStillMapsToAlreadyExists(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"object already exists"}`))
	}))
	t.Cleanup(srv.Close)

	cl, err := client.New(srv.URL, "token")
	require.NoError(t, err)

	_, err = cl.Update(t.Context(), "X", []byte("v"), nil, nil, false)
	require.ErrorIs(t, err, client.ErrAlreadyExists)
}

func TestOtherConflictShowsTheServersMessage(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"slug is reserved by a pending deletion"}`))
	}))
	t.Cleanup(srv.Close)

	cl, err := client.New(srv.URL, "token")
	require.NoError(t, err)

	_, err = cl.Update(t.Context(), "X", []byte("v"), nil, nil, false)
	require.ErrorIs(t, err, client.ErrAlreadyExists)
	require.ErrorContains(t, err, "slug is reserved by a pending deletion")
}

func TestConflictWithNoBodyIsJustAlreadyExists(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
	}))
	t.Cleanup(srv.Close)

	cl, err := client.New(srv.URL, "token")
	require.NoError(t, err)

	_, err = cl.Update(t.Context(), "X", []byte("v"), nil, nil, false)
	require.ErrorIs(t, err, client.ErrAlreadyExists)
	require.EqualError(t, err, client.ErrAlreadyExists.Error())
}

func TestQueryAuditLogSortedPagesPastOnePageWithoutRepeatingOrLosingAnEntry(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)
	for i := range 1100 {
		store.RecordAuditEntry(testserver.AuditLogEntry{
			ObjectID: fmt.Sprintf("secret-%d", i%3), Action: "read", IP: "10.0.0.1",
		})
	}

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	entries, err := cl.QueryAuditLog(t.Context(), client.AuditLogFilter{Sort: "object_id", Order: "desc"})
	require.NoError(t, err)
	require.Len(t, entries, 1100)

	seen := map[int64]bool{}
	for i, e := range entries {
		require.False(t, seen[e.ID], "entry %d repeated", e.ID)
		seen[e.ID] = true

		if i == 0 {
			continue
		}

		prev := entries[i-1]
		require.True(t, prev.ObjectID > e.ObjectID || (prev.ObjectID == e.ObjectID && prev.ID > e.ID),
			"out of order at %d", i)
	}
}

func TestQueryAuditLogNewestFirstPagesPastOnePage(t *testing.T) {
	t.Parallel()

	srv, store, token := testserver.New(t)
	for range 600 {
		store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: "secret-1", Action: "read", IP: "10.0.0.1"})
	}

	cl, err := client.New(srv.URL, token)
	require.NoError(t, err)

	entries, err := cl.QueryAuditLog(t.Context(), client.AuditLogFilter{Order: "desc"})
	require.NoError(t, err)
	require.Len(t, entries, 600)
	require.Equal(t, int64(600), entries[0].ID)
	require.Equal(t, int64(1), entries[599].ID)
}

// A server older than 3.41.0 reads order but ignores cursor, so it answers every
// request with the same first page.
func TestQueryAuditLogStopsWhenTheServerIgnoresTheCursor(t *testing.T) {
	t.Parallel()

	for name, limit := range map[string]*int{"no limit": nil, "limit past one page": new(1000)} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			srv, store, token := testserver.New(t)
			for range 700 {
				store.RecordAuditEntry(testserver.AuditLogEntry{ObjectID: "secret-1", Action: "read", IP: "10.0.0.1"})
			}

			old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				query.Del("cursor")
				r.URL.RawQuery = query.Encode()
				srv.Config.Handler.ServeHTTP(w, r)
			}))
			t.Cleanup(old.Close)

			cl, err := client.New(old.URL, token)
			require.NoError(t, err)

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			_, err = cl.QueryAuditLog(ctx, client.AuditLogFilter{Order: "desc", Limit: limit})
			require.ErrorIs(t, err, client.ErrAuditLogNotPaging)
		})
	}
}
