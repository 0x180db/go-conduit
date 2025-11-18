package conduit

import "context"

type Result[T any] struct {
	Value T
	Err   error
	Ctx   context.Context
}

func Ok[T any](ctx context.Context, value T) Result[T] {
	return Result[T]{
		Value: value,
		Ctx:   ctx,
	}
}

func Error[T any](ctx context.Context, err error) Result[T] {
	return Result[T]{
		Err: err,
		Ctx: ctx,
	}
}

func (r Result[T]) IsError() bool {
	return r.Err != nil
}

func (r Result[T]) IsOk() bool {
	return r.Err == nil
}
