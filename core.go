package conduit

import "context"

func bind[T, N any](r Result[T], fn func(context.Context, T) (N, error)) Result[N] {
	if r.IsError() {
		return Error[N](r.Ctx, r.Err)
	}

	value, err := fn(r.Ctx, r.Value)
	if err != nil {
		return Error[N](r.Ctx, err)
	}

	return Ok(r.Ctx, value)
}

func apply[T any](r Result[T], fn func(context.Context, T) error) Result[T] {
	if r.IsError() {
		return r
	}

	if err := fn(r.Ctx, r.Value); err != nil {
		return Error[T](r.Ctx, err)
	}

	return r
}
