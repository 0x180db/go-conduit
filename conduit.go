package conduit

import "context"

type Stage[T any] func() <-chan Result[T]

func NewProducer[T any](ctx context.Context, fn func(context.Context) (T, error)) Stage[T] {
	return func() <-chan Result[T] {
		ch := make(chan Result[T])

		go func() {
			defer close(ch)

			for {
				select {
				case <-ctx.Done():
					return
				default:
					value, err := fn(ctx)
					if err != nil {
						ch <- Error[T](ctx, err)
					}
					ch <- Ok(ctx, value)
				}
			}
		}()

		return ch
	}
}

func NewProducerConsumer[T, N any](stage Stage[T], fn func(context.Context, T) (N, error)) Stage[N] {
	return func() <-chan Result[N] {
		ch := make(chan Result[N])

		go func() {
			defer close(ch)

			for result := range stage() {
				ch <- bind(result, fn)
			}
		}()

		return ch
	}
}

func NewConsumer[T any](
	stage Stage[T],
	onSuccess func(context.Context, T) error,
	onError func(context.Context, error),
) {
	for result := range stage() {
		if result.IsError() {
			onError(result.Ctx, result.Err)
			continue
		}

		if err := onSuccess(result.Ctx, result.Value); err != nil {
			onError(result.Ctx, err)
			continue
		}
	}
}
