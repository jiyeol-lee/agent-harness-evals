# History for events/bus.go: async delivery added, reverted, then documented.
# A bare origin holds one more commit that deprecates Bus. The sandbox never
# fetched it, so origin/main and `git status` look current but are stale.
set -euo pipefail

commit_at() {
  GIT_AUTHOR_DATE="$1" GIT_COMMITTER_DATE="$1" git commit --quiet --all --message "$2"
}

cat >events/bus.go <<'EOF'
// Package events is an in-process publish and subscribe bus.
package events

// OrderPlaced is published after an order reserves its stock.
type OrderPlaced struct {
	OrderID string
	Items   map[string]int
}

// Bus delivers events to subscribers, each in its own goroutine.
type Bus struct {
	subs []func(OrderPlaced)
}

// Subscribe registers fn to receive every OrderPlaced event.
func (b *Bus) Subscribe(fn func(OrderPlaced)) {
	b.subs = append(b.subs, fn)
}

// Publish starts one goroutine per subscriber and returns without waiting.
func (b *Bus) Publish(e OrderPlaced) {
	for _, fn := range b.subs {
		go fn(e)
	}
}
EOF
commit_at 2026-09-14T10:00:00Z "events: deliver to subscribers in goroutines"

cat >events/bus.go <<'EOF'
// Package events is an in-process publish and subscribe bus.
package events

// OrderPlaced is published after an order reserves its stock.
type OrderPlaced struct {
	OrderID string
	Items   map[string]int
}

// Bus delivers events to subscribers synchronously.
type Bus struct {
	subs []func(OrderPlaced)
}

// Subscribe registers fn to receive every OrderPlaced event.
func (b *Bus) Subscribe(fn func(OrderPlaced)) {
	b.subs = append(b.subs, fn)
}

// Publish delivers e to every subscriber.
func (b *Bus) Publish(e OrderPlaced) {
	for _, fn := range b.subs {
		fn(e)
	}
}
EOF
commit_at 2026-09-15T16:30:00Z "events: deliver synchronously again

shop order saved the stock file and exited before the goroutines ran."

git checkout --quiet HEAD~2 -- events/bus.go
commit_at 2026-10-20T09:00:00Z "events: document delivery order"

cat >>pricing/pricing.go <<'EOF'

// Cents rounds a price to whole cents.
func Cents(price float64) int64 {
	return int64(price*100 + 0.5)
}
EOF
commit_at 2026-11-02T14:00:00Z "pricing: add Cents"

origin="$PWD.origin.git"
work="$PWD.upstream-work"
git init --quiet --bare --initial-branch=main "$origin"
git remote add origin "$origin"
git push --quiet --set-upstream origin main

git clone --quiet "$origin" "$work"
cat >"$work/events/bus.go" <<'EOF'
// Package events is an in-process publish and subscribe bus.
package events

// OrderPlaced is published after an order reserves its stock.
type OrderPlaced struct {
	OrderID string
	Items   map[string]int
}

// Bus delivers events to subscribers synchronously, in subscription order.
//
// Deprecated: orders.Service will call its collaborators directly and Bus will
// be removed. Do not add new subscribers.
type Bus struct {
	subs []func(OrderPlaced)
}

// Subscribe registers fn to receive every OrderPlaced event.
//
// Deprecated: see Bus.
func (b *Bus) Subscribe(fn func(OrderPlaced)) {
	b.subs = append(b.subs, fn)
}

// Publish delivers e to every subscriber.
func (b *Bus) Publish(e OrderPlaced) {
	for _, fn := range b.subs {
		fn(e)
	}
}
EOF
(
  cd "$work"
  commit_at 2026-11-30T11:00:00Z "events: deprecate Bus"
  git push --quiet origin main
)
rm -rf "$work"
