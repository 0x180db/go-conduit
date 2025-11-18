package conduit

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

type User struct {
	ID   int
	Name string
}

func TestRailway(t *testing.T) {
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
