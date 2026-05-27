package stringutils

import "fmt"

// tryCtx holds the result of a Try call.
type tryCtx struct {
	err error
}

// Try executes fn and recovers any panic, converting it to an error.
// Panics that are already errors are stored as-is; other values are wrapped.
func Try(fn func()) *tryCtx {
	ctx := &tryCtx{}
	func() {
		defer func() {
			if r := recover(); r != nil {
				switch e := r.(type) {
				case error:
					ctx.err = e
				default:
					ctx.err = fmt.Errorf("panic: %v", e)
				}
			}
		}()
		fn()
	}()
	return ctx
}

// Catch calls handler with the caught error if one exists.
func (c *tryCtx) Catch(handler func(error)) *tryCtx {
	if c.err != nil {
		handler(c.err)
	}
	return c
}

// GoSafe runs fn in a new goroutine and sends any recovered panic to errCh.
// Sends nil when fn completes without panicking.
//
// Note: Go does not support catching panics across goroutine boundaries.
// A panic in a goroutine cannot be recovered outside that goroutine; this
// helper recovers it internally and forwards the error via a channel.
// errCh must be buffered (capacity ≥ 1) or have a concurrent reader, otherwise
// the goroutine will block indefinitely.
func GoSafe(fn func(), errCh chan<- error) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				switch e := r.(type) {
				case error:
					errCh <- e
				default:
					errCh <- fmt.Errorf("panic: %v", e)
				}
			}
		}()
		fn()
		errCh <- nil
	}()
}
