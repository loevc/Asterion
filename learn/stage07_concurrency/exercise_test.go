package stage07_concurrency

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestParallelCount(t *testing.T) {
	if got := ParallelCount(20, 1000); got != 20000 {
		t.Fatal(got)
	}
	if ParallelCount(0, 10) != 0 || ParallelCount(2, 0) != 0 || ParallelCount(-1, 10) != 0 {
		t.Fatal("nonpositive")
	}
}
func TestSend(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out := make(chan int, 1)
	if err := Send(ctx, out, 7); err != nil {
		t.Fatal(err)
	}
	if <-out != 7 {
		t.Fatal("value")
	}
	cancel()
	if err := Send(ctx, nil, 8); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func TestStream(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out := Stream(ctx, []int{1, 2, 3})
	if cap(out) != 0 {
		t.Fatal("must be unbuffered")
	}
	var got []int
	for {
		select {
		case n, ok := <-out:
			if !ok {
				if !reflect.DeepEqual(got, []int{1, 2, 3}) {
					t.Fatal(got)
				}
				return
			}
			got = append(got, n)
		case <-ctx.Done():
			t.Fatal("stream did not finish")
		}
	}
}
func TestStreamCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	out := Stream(ctx, []int{1, 2, 3})
	select {
	case n, ok := <-out:
		if !ok || n != 1 {
			t.Fatal("first value")
		}
	case <-time.After(time.Second):
		t.Fatal("first send blocked")
	}
	cancel()
	deadline := time.After(time.Second)
	for {
		select {
		case _, ok := <-out:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("producer failed to close after cancellation")
		}
	}
}
func TestEmptyStream(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	select {
	case _, ok := <-Stream(ctx, nil):
		if ok {
			t.Fatal("unexpected value")
		}
	case <-ctx.Done():
		t.Fatal("empty stream not closed")
	}
}
