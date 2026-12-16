package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	hushhush "github.com/alrayyes/hush-hush-go/v5"
)

// auditLogPageMax is the server's own page-size cap (api/openapi.yaml's
// GET /audit-log limit parameter, max 500).
const auditLogPageMax = 500

// ErrNoOwnerKey is returned by OwnerPublicKey for an owner who hasn't
// completed a first registration, so has no escrowed identity key yet.
var ErrNoOwnerKey = errors.New("owner has no escrowed identity public key yet")

// Sentinel errors mapped from the server's documented status codes -
// callers match on these rather than inspecting a status code themselves.
var (
	ErrUnauthorized  = errors.New("missing or invalid bearer token")
	ErrNotFound      = errors.New("object not found")
	ErrAlreadyExists = errors.New("object already exists")
	// ErrSeveralVariants is the server's 409 for a name that holds more
	// than one variant, addressed without saying which.
	ErrSeveralVariants = errors.New("name has several variants; pass --id or --consumer to say which (ids are in list --json)")
)

// CallOption adjusts one call that addresses an existing object by name:
// Get, Update, Patch, Delete and UsedBy.
type CallOption func(*callConfig)

type callConfig struct {
	variantID string
	consumer  string
}

// WithVariant addresses one variant of a name that has several, by the
// UUID list --json shows. Without it a name with one variant is addressed
// as always, and one with several is ErrSeveralVariants.
func WithVariant(id string) CallOption {
	return func(c *callConfig) { c.variantID = id }
}

// WithConsumer addresses the one variant of a name whose consumers include
// consumer, for a caller who knows who reads the value and not its UUID.
// Giving it together with WithVariant is the server's 400.
func WithConsumer(consumer string) CallOption {
	return func(c *callConfig) { c.consumer = consumer }
}

// objectOptions is the SDK's form of opts.
func objectOptions(opts []CallOption) []hushhush.ObjectOption {
	var cfg callConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	var out []hushhush.ObjectOption

	if cfg.variantID != "" {
		out = append(out, hushhush.WithVariantID(cfg.variantID))
	}

	if cfg.consumer != "" {
		out = append(out, hushhush.WithConsumer(cfg.consumer))
	}

	return out
}

// ErrUnexpectedStatus anchors an unmapped status's error to something
// errors.Is can match, since the status code and server message vary per
// call and can't be a fixed sentinel on their own.
var ErrUnexpectedStatus = errors.New("unexpected status")

// ErrAuditLogNotPaging means the server answered a later audit-log page with
// the one before it, which a server without cursor support does.
var ErrAuditLogNotPaging = errors.New("the server does not page a sorted or reversed audit log; it needs hush-hush v3.41.0 or later")

// ErrConsumerNoPublicKey is returned by ConsumerPublicKey for a name not in
// the consumer directory at all, or in it but with no key registered -
// either way there's nothing to seal to.
var ErrConsumerNoPublicKey = errors.New("consumer has no registered public key")

// ObjectMetadata is what a successful create, update, or list returns.
// Matches components.schemas.ObjectMetadata in api/openapi.yaml. JSON tags
// exist for List's --json output, the first place this type is ever
// marshaled. Slug, not ID: the server's own internal id is a separate,
// opaque value this API never exposes (alrayyes/Hush-Hush#404).
// ID is the variant's UUID: several objects can share a slug, and this is
// what tells them apart.
type ObjectMetadata struct {
	ID          string   `json:"id"`
	Slug        string   `json:"slug"`
	UsedBy      []string `json:"used_by,omitempty"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags"`
	// CreatedAt through UpdatedBy are only set by List: the server leaves
	// them out of a create or update response, and CreatedBy/UpdatedBy
	// are also nil for an object that predates auditing.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	CreatedBy *Actor     `json:"created_by,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	UpdatedBy *Actor     `json:"updated_by,omitempty"`
}

// Actor is who performed an audited write: Type is "session", "token" or
// "consumer_token", and ID that actor's own id.
type Actor struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// Client is a hush-hush API client. Token is the write-path bearer token;
// it's sent on every request, and reads simply ignore it server-side.
type Client struct {
	Caller string

	sdk *hushhush.Client
}

// New returns a Client backed by the hush-hush-go SDK.
func New(baseURL, token string) (*Client, error) {
	sdk, err := hushhush.NewClient(baseURL, hushhush.WithAPIKey(token))
	if err != nil {
		return nil, fmt.Errorf("build hush-hush-go client: %w", err)
	}

	return &Client{sdk: sdk}, nil
}

// Create stores value under id, sealed to usedBy's recipients before this
// is ever called - the client itself does no sealing. description is fixed
// at creation, the same as usedBy. tags are optional labels; the server
// lower-cases and de-duplicates them.
func (c *Client) Create(ctx context.Context, id string, value []byte, usedBy []string, description string, tags []string, keepReadableCopy bool) (ObjectMetadata, error) {
	req := hushhush.CreateObjectRequest{Slug: id, Value: value}
	if keepReadableCopy {
		req.KeepReadableCopy = &keepReadableCopy
	}

	if len(usedBy) > 0 {
		req.UsedBy = &usedBy
	}

	if description != "" {
		req.Description = &description
	}

	if len(tags) > 0 {
		req.Tags = &tags
	}

	meta, err := c.sdk.CreateObject(ctx, req, c.Caller)
	if err != nil {
		return ObjectMetadata{}, mapError(err)
	}

	return toObjectMetadata(meta), nil
}

// Get fetches an object's stored ciphertext exactly as sealed.
func (c *Client) Get(ctx context.Context, id string, opts ...CallOption) ([]byte, error) {
	value, err := c.sdk.GetObject(ctx, id, c.Caller, objectOptions(opts)...)
	if err != nil {
		return nil, mapError(err)
	}

	return value, nil
}

// Update replaces id's stored value, leaving its used_by metadata
// unchanged. A nil tags leaves the object's tags alone; a non-nil one
// replaces them, and an empty one clears them.
func (c *Client) Update(ctx context.Context, id string, value []byte, tags, usedBy *[]string, keepReadableCopy bool, opts ...CallOption) (ObjectMetadata, error) {
	req := hushhush.UpdateObjectRequest{Value: value, Tags: tags, UsedBy: usedBy}
	if keepReadableCopy {
		req.KeepReadableCopy = &keepReadableCopy
	}

	meta, err := c.sdk.UpdateObject(ctx, id, req, c.Caller, objectOptions(opts)...)
	if err != nil {
		return ObjectMetadata{}, mapError(err)
	}

	return toObjectMetadata(meta), nil
}

// Patch changes id's description, tags or slug without touching its sealed
// value. A nil field stays as it is; a non-nil empty description or tags
// clears it. A new slug renames every variant of the name.
func (c *Client) Patch(ctx context.Context, id string, description, slug *string, tags *[]string, opts ...CallOption) (ObjectMetadata, error) {
	meta, err := c.sdk.PatchObject(ctx, id, hushhush.PatchObjectRequest{Description: description, Slug: slug, Tags: tags}, c.Caller, objectOptions(opts)...)
	if err != nil {
		return ObjectMetadata{}, mapError(err)
	}

	return toObjectMetadata(meta), nil
}

// OwnerPublicKey returns the owner's escrowed identity public key, the age
// recipient to add before sealing when the owner wants a readable copy. It
// needs a token, and returns ErrNoOwnerKey when none is registered yet.
func (c *Client) OwnerPublicKey(ctx context.Context) (string, error) {
	identity, err := c.sdk.GetOwnerIdentity(ctx)
	if err != nil {
		return "", mapError(err)
	}

	if identity.PublicKey == nil || *identity.PublicKey == "" {
		return "", ErrNoOwnerKey
	}

	return *identity.PublicKey, nil
}

// Delete permanently removes id.
func (c *Client) Delete(ctx context.Context, id string, opts ...CallOption) error {
	if err := c.sdk.DeleteObject(ctx, id, c.Caller, objectOptions(opts)...); err != nil {
		return mapError(err)
	}

	return nil
}

// ListFilter narrows List. A zero field filters nothing.
type ListFilter = hushhush.ListObjectsFilter

// List returns every stored object's metadata, sorted by id - never the
// value. Requires a credential, unlike Get: enumerating every object is a
// capability none of the other, id-scoped reads grant on their own.
func (c *Client) List(ctx context.Context, filter ListFilter) ([]ObjectMetadata, error) {
	metas, err := c.sdk.ListObjectsFiltered(ctx, filter)
	if err != nil {
		return nil, mapError(err)
	}

	result := make([]ObjectMetadata, 0, len(metas))

	for _, m := range metas {
		// Checked here too: a server older than hush-hush v4.1.0 ignores
		// the parameter and returns everything.
		if filter.Slug == "" || m.Slug == filter.Slug {
			result = append(result, toObjectMetadata(&m))
		}
	}

	return result, nil
}

// UsedBy returns id's recorded consumers - unauthenticated, matching Get's
// auth boundary rather than List's, which needs a credential.
func (c *Client) UsedBy(ctx context.Context, id string, opts ...CallOption) ([]string, error) {
	usedBy, err := c.sdk.GetObjectUsedBy(ctx, id, objectOptions(opts)...)
	if err != nil {
		return nil, mapError(err)
	}

	return usedBy.UsedBy, nil
}

// ConsumerPublicKey resolves name's registered age public key from the
// server's consumer directory - the lookup inject uses to seal to a
// --used-by consumer with no explicit --recipients override.
func (c *Client) ConsumerPublicKey(ctx context.Context, name string) (string, error) {
	key, err := c.sdk.GetConsumerPublicKey(ctx, name)
	if err != nil {
		return "", mapError(err)
	}

	if key == nil {
		return "", fmt.Errorf("%w: %s", ErrConsumerNoPublicKey, name)
	}

	return *key, nil
}

// AuthStatus reports whether hush-hush has an admin account bootstrapped
// yet. Matches hushhush.AuthStatus.
type AuthStatus struct {
	Bootstrapped bool `json:"bootstrapped"`
}

// AuthStatus asks whether the target server has an admin account
// bootstrapped yet - unauthenticated, matching the SDK's own AuthStatus
// doc comment: no credential is required to call it.
func (c *Client) AuthStatus(ctx context.Context) (AuthStatus, error) {
	status, err := c.sdk.AuthStatus(ctx)
	if err != nil {
		return AuthStatus{}, mapError(err)
	}

	return AuthStatus{Bootstrapped: status.Bootstrapped}, nil
}

// AuditLogEntry is one row of hush-hush's audit trail. JSON tags match
// api/openapi.yaml's AuditLogEntry shape exactly, since audit-log's
// --format json output encodes this type directly (design.md).
type AuditLogEntry struct {
	ID        int64     `json:"id"`
	Action    string    `json:"action"`
	ObjectID  string    `json:"object_id"`
	Timestamp time.Time `json:"timestamp"`
	Caller    *string   `json:"caller,omitempty"`
	IP        string    `json:"ip"`
	ActorType *string   `json:"actor_type,omitempty"`
	ActorID   *string   `json:"actor_id,omitempty"`
}

// AuditLogFilter narrows QueryAuditLog; filters combine with AND. Token
// maps onto the server's verified actor filter (a token id, or the admin
// account's own actor id) - named for the CLI's own --token flag rather
// than the SDK's "actor" vocabulary. Limit caps how many entries in total
// QueryAuditLog returns across every page it requests, not a single
// page's size; nil means fetch everything the server has.
type AuditLogFilter struct {
	ObjectID *string
	Caller   *string
	Token    *string
	Since    *time.Time
	Until    *time.Time
	Limit    *int
	// Sort is object_id, action or actor; empty orders by entry id.
	Sort string
	// Order is asc or desc; empty is the server's ascending.
	Order string
	// Action keeps entries with any of these actions; NotAction drops them.
	// With both, an entry must match Action and not match NotAction.
	Action    []string
	NotAction []string
}

// QueryAuditLog returns every entry matching filter, oldest first unless
// filter.Sort or filter.Order say otherwise. It pages through the server's
// own cursor rather than truncating one unpaginated response (design.md's
// paging decision): the first request's limit comes from filter.Limit capped
// at 500, and further pages are requested from the previous page's last
// entry's id until filter.Limit entries have been collected or a short page
// (fewer than requested) signals nothing is left. The default order pages
// with after; a sorted or reversed one needs cursor, which follows it.
func (c *Client) QueryAuditLog(ctx context.Context, filter AuditLogFilter) ([]AuditLogEntry, error) {
	pageLimit := int32(auditLogPageMax)
	if filter.Limit != nil && *filter.Limit > 0 && *filter.Limit < auditLogPageMax {
		pageLimit = int32(*filter.Limit)
	}

	query := auditLogQuery(filter, pageLimit)

	var result []AuditLogEntry

	for {
		page, err := c.sdk.QueryAuditLog(ctx, query)
		if err != nil {
			return nil, mapError(err)
		}

		if repeatsAuditLogPage(query, page) {
			return nil, ErrAuditLogNotPaging
		}

		for _, e := range page {
			result = append(result, toAuditLogEntry(e))
			if filter.Limit != nil && len(result) >= *filter.Limit {
				return result, nil
			}
		}

		if len(page) < int(pageLimit) {
			return result, nil
		}

		nextAuditLogPage(&query, page[len(page)-1].Id)
	}
}

// auditLogQuery is filter as the SDK's first page request.
func auditLogQuery(filter AuditLogFilter, pageLimit int32) hushhush.AuditLogFilter {
	query := hushhush.AuditLogFilter{
		ObjectID: filter.ObjectID,
		Caller:   filter.Caller,
		Actor:    filter.Token,
		From:     filter.Since,
		To:       filter.Until,
		Limit:    &pageLimit,
	}
	if filter.Sort != "" {
		query.Sort = new(hushhush.AuditSort(filter.Sort))
	}

	if filter.Order != "" {
		query.Order = new(hushhush.AuditOrder(filter.Order))
	}

	query.Action = auditActions(filter.Action)
	query.NotAction = auditActions(filter.NotAction)

	return query
}

// auditActions converts action names to the SDK's type; the server rejects
// a name it doesn't know, so there's no list to keep in step here.
func auditActions(names []string) []hushhush.AuditAction {
	actions := make([]hushhush.AuditAction, 0, len(names))
	for _, name := range names {
		actions = append(actions, hushhush.AuditAction(name))
	}

	return actions
}

// repeatsAuditLogPage reports whether page still ends at the cursor it was
// asked to start after, so asking again would never get further.
func repeatsAuditLogPage(query hushhush.AuditLogFilter, page []hushhush.AuditLogEntry) bool {
	return query.Cursor != nil && len(page) > 0 && page[len(page)-1].Id == *query.Cursor
}

// nextAuditLogPage continues query after the entry with id last.
func nextAuditLogPage(query *hushhush.AuditLogFilter, last int64) {
	if query.Sort == nil && query.Order == nil {
		query.After = &last

		return
	}

	query.Cursor = &last
}

// AuditLogFilterOptions is every value the log holds that QueryAuditLog can be
// filtered by. JSON tags match api/openapi.yaml's AuditLogFilterOptions.
type AuditLogFilterOptions struct {
	ObjectIDs []string           `json:"object_ids"`
	Actors    []AuditActorOption `json:"actors"`
	Callers   []string           `json:"callers"`
}

// AuditActorOption is one verified actor: Value is what the actor filter
// takes, Label is what to show for it.
type AuditActorOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// AuditLogFilterOptions returns the object ids, actors and callers the audit
// log holds. None of the three lists is ever nil.
func (c *Client) AuditLogFilterOptions(ctx context.Context) (AuditLogFilterOptions, error) {
	options, err := c.sdk.AuditLogFilterOptions(ctx)
	if err != nil {
		return AuditLogFilterOptions{}, mapError(err)
	}

	result := AuditLogFilterOptions{
		ObjectIDs: append([]string{}, options.ObjectIds...),
		Actors:    make([]AuditActorOption, 0, len(options.Actors)),
		Callers:   append([]string{}, options.Callers...),
	}
	for _, a := range options.Actors {
		result.Actors = append(result.Actors, AuditActorOption{Value: a.Value, Label: a.Label})
	}

	return result, nil
}

func toAuditLogEntry(e hushhush.AuditLogEntry) AuditLogEntry {
	entry := AuditLogEntry{
		ID:        e.Id,
		Action:    string(e.Action),
		ObjectID:  e.ObjectId,
		Timestamp: e.Timestamp,
		Caller:    e.Caller,
		IP:        e.Ip,
		ActorID:   e.ActorId,
	}

	if e.ActorType != nil {
		actorType := string(*e.ActorType)
		entry.ActorType = &actorType
	}

	return entry
}

func toObjectMetadata(m *hushhush.ObjectMetadata) ObjectMetadata {
	meta := ObjectMetadata{ID: m.Id.String(), Slug: m.Slug, Tags: m.Tags}
	if meta.Tags == nil {
		meta.Tags = []string{}
	}

	if m.UsedBy != nil {
		meta.UsedBy = *m.UsedBy
	}

	if m.Description != nil {
		meta.Description = *m.Description
	}

	meta.CreatedAt, meta.UpdatedAt = m.CreatedAt, m.UpdatedAt

	// hush-hush-go doesn't alias its Actor type, so the fields are read
	// off each pointer directly.
	if m.CreatedBy != nil {
		meta.CreatedBy = &Actor{ID: m.CreatedBy.Id, Type: m.CreatedBy.Type}
	}

	if m.UpdatedBy != nil {
		meta.UpdatedBy = &Actor{ID: m.UpdatedBy.Id, Type: m.UpdatedBy.Type}
	}

	return meta
}

// mapError translates the SDK's *hushhush.APIError into this package's
// sentinels, so callers keep matching on client.Err* regardless of which
// transport sits underneath.
func mapError(err error) error {
	var apiErr *hushhush.APIError
	if !errors.As(err, &apiErr) {
		return fmt.Errorf("call hush-hush server: %w", err)
	}

	switch apiErr.StatusCode {
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusConflict:
		if strings.Contains(apiErr.Message, "several variants") {
			return ErrSeveralVariants
		}

		// The sentinel stays matchable, but a conflict the server explains
		// shows its own reason rather than reading as a duplicate.
		if apiErr.Message == "" || strings.EqualFold(apiErr.Message, ErrAlreadyExists.Error()) {
			return ErrAlreadyExists
		}

		return fmt.Errorf("%w: %s", ErrAlreadyExists, apiErr.Message)
	default:
		if apiErr.Message != "" {
			return fmt.Errorf("%w %d: %s", ErrUnexpectedStatus, apiErr.StatusCode, apiErr.Message)
		}

		return fmt.Errorf("%w %d", ErrUnexpectedStatus, apiErr.StatusCode)
	}
}

// Health is the server's liveness answer. Matches hushhush.Health.
type Health struct {
	Status      string  `json:"status"`
	Environment *string `json:"environment,omitempty"`
}

// Health asks whether the target server is up - unauthenticated, like
// AuthStatus.
func (c *Client) Health(ctx context.Context) (Health, error) {
	health, err := c.sdk.Health(ctx)
	if err != nil {
		return Health{}, mapError(err)
	}

	return Health{Status: health.Status, Environment: health.Environment}, nil
}

// Ready asks whether the target server can serve a request - its database
// answers - unlike Health, which stays green while the process is up. A
// 503 comes back as an error. Unauthenticated. The returned Health carries
// only a Status: readiness has no environment label.
func (c *Client) Ready(ctx context.Context) (Health, error) {
	ready, err := c.sdk.Ready(ctx)
	if err != nil {
		return Health{}, mapError(err)
	}

	return Health{Status: string(ready.Status)}, nil
}

// OwnerIdentity is the owner's escrowed identity. PublicKey is empty until an
// owner has registered one.
type OwnerIdentity struct {
	PublicKey string `json:"public_key,omitempty"`
}

// OwnerIdentity reads the owner's escrowed public key.
func (c *Client) OwnerIdentity(ctx context.Context) (OwnerIdentity, error) {
	key, err := c.OwnerPublicKey(ctx)
	if err != nil && !errors.Is(err, ErrNoOwnerKey) {
		return OwnerIdentity{}, err
	}

	return OwnerIdentity{PublicKey: key}, nil
}
