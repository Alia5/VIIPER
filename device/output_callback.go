package device

import "sync/atomic"

// OutputCallback delivers device feedback to the current listener.
// Its zero value is ready for use. Do not copy it after first use.
type OutputCallback[T any] struct {
	callback atomic.Pointer[func(T)]
}

// SetOutputCallback replaces the listener, or clears it if f is nil.
// The returned function removes only this registration, so a disconnect
// cannot clear a newer stream's callback.
func (c *OutputCallback[T]) SetOutputCallback(f func(T)) func() {
	var callback *func(T)
	if f != nil {
		callback = &f
	}
	c.callback.Store(callback)
	return func() {
		c.callback.CompareAndSwap(callback, nil)
	}
}

// EmitOutput calls the current listener synchronously, if one is registered.
func (c *OutputCallback[T]) EmitOutput(state T) {
	if callback := c.callback.Load(); callback != nil {
		(*callback)(state)
	}
}
