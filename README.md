# go-conduit
Concurrent and multi-stage pipelines in Go

## Features
- **Railway Oriented**: Data flows through either success or error path
- **Simple API**: Three primitives - Producer, ProducerConsumer, Consumer
- **Context Aware**: Built-in context propagation and cancellation
- **Backpressure**: Natural flow control through Go channels
- **Type Safe**: Leverage Go generics for compile-time safety

## Installation

```bash
go get github.com/0x180db/go-conduit
```

## Quick Start

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "time"
    
    "github.com/0x180db/go-conduit"
)

type User struct {
    ID   int
    Name string
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	counter := 0

	producer := NewProducer(ctx, func(ctx context.Context) (int, error) {
		counter++
		if counter > 6 {
			cancel()
		}
		time.Sleep(100 * time.Millisecond)
		return counter, nil
	})

	loader := NewProducerConsumer(producer, func(ctx context.Context, id int) (User, error) {
		if id > 5 {
			return User{}, errors.New(fmt.Sprintf("user %d not found", id))
		}
		return User{ID: id, Name: fmt.Sprintf("User %d", id)}, nil
	})

	NewConsumer(
		loader,
		func(ctx context.Context, user User) error {
			fmt.Printf("Loaded user: %s\n", user.Name)
			return nil
		},
		func(ctx context.Context, err error) {
			fmt.Printf("Error: %v\n", err)
		},
	)
}
```

Output:
```sh
Loaded user: User 1
Loaded user: User 2
Loaded user: User 3
Loaded user: User 4
Loaded user: User 5
Error: user 6 not found
Error: user 7 not found
```

## Core Concepts

### Producer

Generates data stream. Runs until error occurs or context is cancelled.

```go
producer := conduit.NewProducer(ctx, func(ctx context.Context) (T, error) {
    // generate data
    return value, nil
})
```

### ProducerConsumer

Transforms data from one type to another. Can be chained multiple times.

```go
processor := conduit.NewProducerConsumer(stage, func(ctx context.Context, input T) (output N, error) {
    // transform data
    return output, nil
})
```

### Consumer

Terminal stage with two handlers: one for success path, one for error path.

```go
conduit.NewConsumer(
    stage,
    func(ctx context.Context, value T) error {
        // handle success
        return nil
    },
    func(ctx context.Context, err error) {
        // handle error
    },
)
```

## Railway Oriented Programming

Data flows through either success or error path. When an error occurs at any stage, the flow switches to the error path and continues processing:

```
Producer → ProducerConsumer → ProducerConsumer → Consumer
   ↓              ↓                  ↓                ↓
  [OK]          [OK]              [OK]  ──────────→  onSuccess()
   ↓              ↓                  ↓                ↓
  [OK]          [OK]              [ERROR] ─────────→  onError()
   ↓              ↓                  ↓
  [OK]          [ERROR] ─────────────────────────→  onError()
```

## Context Cancellation

Graceful shutdown is handled automatically through context cancellation:

```go
ctx, cancel := context.WithCancel(context.Background())

// start pipeline
go func() {
    conduit.NewConsumer(stage, onSuccess, onError)
}()

// cancel when needed
cancel()
```

## License

MIT
