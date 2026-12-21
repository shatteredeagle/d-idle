package combat

import "context"

// Emitters of a survival verdict (card causefields-hero). An untagged context is the bot's guard path, the only caller
// of Fighter.Act from outside this package; the fight loop and the boss runner tag theirs with WithCause.
const (
	EmitterGuard = "guard"
	EmitterFight = "fight"
	EmitterBoss  = "boss"
)

type emitCtxKey struct{}

type emitCtxVal struct{ emitter, cause string }

// WithCause tags ctx so the potion and portal lines written below it carry emitter and cause. An empty cause keeps the
// default (the safety action's name).
func WithCause(ctx context.Context, emitter, cause string) context.Context {
	return context.WithValue(ctx, emitCtxKey{}, emitCtxVal{emitter, cause})
}

// causeAttrs returns the log attributes of a line written under ctx. def is the cause when the context names none.
func causeAttrs(ctx context.Context, def string) []any {
	v, ok := ctx.Value(emitCtxKey{}).(emitCtxVal)
	if !ok {
		return []any{"emitter", EmitterGuard, "cause", def}
	}
	if v.cause == "" {
		v.cause = def
	}
	return []any{"emitter", v.emitter, "cause", v.cause}
}

// infoC is info with the emitter and cause of ctx appended.
func (f *Fighter) infoC(ctx context.Context, def, msg string, args ...any) {
	f.info(msg, append(args, causeAttrs(ctx, def)...)...)
}

// noteTownIntent tells OnTownIntent who cast a town portal. The guard's own casts stay with the bot, which notes them
// before it calls Act (noteGuardExit), so only a tagged context is passed on.
func (f *Fighter) noteTownIntent(ctx context.Context) {
	v, ok := ctx.Value(emitCtxKey{}).(emitCtxVal)
	if !ok || f.OnTownIntent == nil {
		return
	}
	if v.cause == "" {
		v.cause = "town-portal"
	}
	f.OnTownIntent(v.emitter, v.cause)
}
