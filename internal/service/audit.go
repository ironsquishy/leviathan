package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/ironsquishy/leviathan/internal/store"
)

// Action names one kind of audit event. Values are stored in the
// database and shown in the dashboard, so don't rename them.
type Action string

const (
	ActionLogin       Action = "auth.login"
	ActionLoginFailed Action = "auth.login_failed"
	ActionLogout      Action = "auth.logout"

	ActionServerCreate   Action = "server.create"
	ActionServerDelete   Action = "server.delete"
	ActionServerStart    Action = "server.start"
	ActionServerStop     Action = "server.stop"
	ActionServerSettings Action = "server.settings"
	ActionServerLimits   Action = "server.limits"
	ActionServerCommand  Action = "server.command"
	ActionModUpload      Action = "mod.upload"
	ActionModDelete      Action = "mod.delete"

	ActionUserCreate           Action = "user.create"
	ActionUserRole             Action = "user.role"
	ActionUserDelete           Action = "user.delete"
	ActionUserPassphraseReset  Action = "user.passphrase_reset"
	ActionUserPassphraseChange Action = "user.passphrase_change"

	ActionTwoFactorEnable  Action = "2fa.enable"
	ActionTwoFactorDisable Action = "2fa.disable"
	ActionTwoFactorReset   Action = "2fa.reset"
)

// Actions returns every action, for the dashboard's filter list.
func Actions() []Action {
	return []Action{
		ActionLogin, ActionLoginFailed, ActionLogout,
		ActionServerCreate, ActionServerDelete, ActionServerStart, ActionServerStop,
		ActionServerSettings, ActionServerLimits, ActionServerCommand, ActionModUpload, ActionModDelete,
		ActionUserCreate, ActionUserRole, ActionUserDelete,
		ActionUserPassphraseReset, ActionUserPassphraseChange,
		ActionTwoFactorEnable, ActionTwoFactorDisable, ActionTwoFactorReset,
	}
}

// cliActor is the name recorded when nobody is logged in, which means the
// action came from a leviathan command run on the machine.
const cliActor = "cli"

// Entry is one thing to record. The service fills in who and when.
type Entry struct {
	Action Action
	Target string // what it was done to: a server or user name
	Detail string // extra facts, e.g. "VISITOR → CREW"; never secrets

	// Actor names who did it when nobody is logged in yet, as during a
	// login. ActorID goes with it when the user is known.
	Actor   string
	ActorID int64
}

// AuditEvent is one recorded event as the rest of the app sees it.
type AuditEvent struct {
	ID     int64
	At     time.Time
	Actor  string
	Action Action
	Target string
	Detail string
	IP     string
}

// recorder is what other services need from the audit log. Services
// start with nopRecorder, so tests and the CLI work without a log.
type recorder interface {
	Record(ctx context.Context, e Entry)
}

type nopRecorder struct{}

func (nopRecorder) Record(context.Context, Entry) {}

// auditStore is what Audit needs from the database layer.
type auditStore interface {
	InsertAuditEvent(ctx context.Context, e store.AuditEvent) (int64, error)
	ListAuditEvents(ctx context.Context, f store.AuditFilter) ([]store.AuditEvent, error)
	DeleteAuditEventsBefore(ctx context.Context, t time.Time) (int64, error)
}

// Audit records what users do and lets the Admiral and Captains read it.
type Audit struct {
	store auditStore
	now   func() time.Time
}

// NewAudit returns an Audit service backed by s.
func NewAudit(s auditStore) *Audit {
	return &Audit{store: s, now: time.Now}
}

// recordTimeout bounds one insert. SQLite is local, so this is generous.
const recordTimeout = 5 * time.Second

// Record saves e with the logged-in user (if any), the client's IP and
// the time. It never fails the action being recorded: if the database
// write fails, it logs a warning instead.
func (a *Audit) Record(ctx context.Context, e Entry) {
	row := store.AuditEvent{
		At:        a.now(),
		ActorID:   e.ActorID,
		ActorName: e.Actor,
		Action:    string(e.Action),
		Target:    e.Target,
		Detail:    e.Detail,
		IP:        ClientIPFrom(ctx),
	}

	if u, ok := UserFrom(ctx); ok {
		row.ActorID, row.ActorName = u.ID, u.Username
	}
	if row.ActorName == "" {
		row.ActorName = cliActor
	}

	// The action already happened, so record it even if the request was
	// cancelled meanwhile: WithoutCancel keeps ctx's values, not its end.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	if _, err := a.store.InsertAuditEvent(ctx, row); err != nil {
		slog.WarnContext(ctx, "audit log write failed", "action", e.Action, "err", err)
	}
}

// AuditFilter narrows List. Zero values mean "any".
type AuditFilter struct {
	Limit  int   // default 50, at most 200
	Before int64 // the id of the last event already shown, for paging
	Action Action
	Actor  string
}

// Page sizes for List.
const (
	defaultAuditLimit = 50
	maxAuditLimit     = 200
)

// List returns events matching f, newest first. It needs audit.view.
func (a *Audit) List(ctx context.Context, f AuditFilter) ([]AuditEvent, error) {
	if _, err := requirePermission(ctx, PermAuditView); err != nil {
		return nil, err
	}

	limit := f.Limit
	if limit <= 0 {
		limit = defaultAuditLimit
	}
	limit = min(limit, maxAuditLimit)

	rows, err := a.store.ListAuditEvents(ctx, store.AuditFilter{
		Limit:  limit,
		Before: f.Before,
		Action: string(f.Action),
		Actor:  f.Actor,
	})

	if err != nil {
		return nil, err
	}
	out := make([]AuditEvent, 0, len(rows))
	for _, r := range rows {
		out = append(out, AuditEvent{
			ID: r.ID, At: r.At, Actor: r.ActorName, Action: Action(r.Action),
			Target: r.Target, Detail: r.Detail, IP: r.IP,
		})
	}
	return out, nil
}

// AuditRetention is how long events are kept.
const AuditRetention = 90 * 24 * time.Hour

// Prune deletes events older than AuditRetention and returns how many.
// The server runs it at startup and once a day; it needs no permission.
func (a *Audit) Prune(ctx context.Context) (int64, error) {
	return a.store.DeleteAuditEventsBefore(ctx, a.now().Add(-AuditRetention))
}
