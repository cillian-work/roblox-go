package violet

import "github.com/cillian-work/roblox-go/pkg/rbx"

type Initializable interface {
	OnInit()
}

type Startable interface {
	OnStart()
}

type Tickable interface {
	OnTick(dt float64)
}

type Event[T any] struct {
	Name string
}

func NewEvent[T any](name string) *Event[T] {
	return &Event[T]{Name: name}
}

func (e *Event[T]) Fire(player *rbx.Player, payload T) {}

func (e *Event[T]) FireAll(payload T) {}

func (e *Event[T]) FireServer(payload T) {}

func (e *Event[T]) OnServer(fn func(player *rbx.Player, payload T)) *rbx.RBXScriptConnection {
	return nil
}

func (e *Event[T]) OnClient(fn func(payload T)) *rbx.RBXScriptConnection {
	return nil
}

func (e *Event[T]) Use(fn func(player *rbx.Player, payload T) bool) *Event[T] {
	return e
}

func (e *Event[T]) RateLimit(minSeconds float64) *Event[T] {
	return e
}

func NewUnreliableEvent[T any](name string) *Event[T] {
	return &Event[T]{Name: name}
}

type Function[Req any, Res any] struct {
	Name string
}

func NewFunction[Req any, Res any](name string) *Function[Req, Res] {
	return &Function[Req, Res]{Name: name}
}

func (f *Function[Req, Res]) InvokeServer(req Req) Res {
	var zero Res
	return zero
}

func (f *Function[Req, Res]) InvokeClient(player *rbx.Player, req Req) Res {
	var zero Res
	return zero
}

func (f *Function[Req, Res]) OnServer(fn func(player *rbx.Player, req Req) Res) {}

func (f *Function[Req, Res]) OnClient(fn func(req Req) Res) {}

func (f *Function[Req, Res]) Use(fn func(player *rbx.Player, req Req) bool) *Function[Req, Res] {
	return f
}

func (f *Function[Req, Res]) RateLimit(minSeconds float64) *Function[Req, Res] {
	return f
}

func RegisterService(name string, service any) {}

func RegisterServiceWithDeps(name string, service any, deps ...string) {}

func RegisterController(name string, controller any) {}

type Store[T any] struct{}

func NewStore[T any](initial T) *Store[T] {
	return &Store[T]{}
}

func (s *Store[T]) Get() T {
	var zero T
	return zero
}

func (s *Store[T]) Set(value T) {}

func (s *Store[T]) Subscribe(fn func(value T)) func() {
	return func() {}
}

func Get[T any](name string) T {
	var zero T
	return zero
}

func RegisterComponent(tag string, constructor func(inst *rbx.Instance) any) {}

func Start() {}
