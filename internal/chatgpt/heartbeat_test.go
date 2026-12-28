package chatgpt

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestCompactionHeartbeatOnlyDuringSilence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reader, writer := io.Pipe()
		defer reader.Close()
		defer writer.Close()
		const interval = 10 * time.Second
		var events []string
		stream := messageStream{emit: func(name string, data object) error {
			if data["type"] != name {
				t.Errorf("missing type for %s", name)
			}
			events = append(events, name)
			return nil
		}}
		done := make(chan error, 1)
		go func() { done <- translateCompactionStream(reader, &stream, interval) }()
		send := func(data string) {
			t.Helper()
			if _, err := io.WriteString(writer, "data: "+data+"\n\n"); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}

		time.Sleep(2 * interval)
		synctest.Wait()
		if len(events) != 0 {
			t.Fatal("sent a heartbeat before message_start")
		}
		send(`{"type":"response.created","response":{"id":"resp_test"}}`)
		time.Sleep(2*interval + time.Second)
		synctest.Wait()
		if !slices.Equal(events, []string{"message_start", "ping", "ping"}) {
			t.Fatalf("unexpected events during silence: %v", events)
		}
		time.Sleep(7 * time.Second)
		send(`{"type":"response.output_text.delta","delta":"summary"}`)
		time.Sleep(3 * time.Second)
		send(`{"type":"response.completed"}`)
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * interval)
		synctest.Wait()
		want := []string{"message_start", "ping", "ping", "content_block_start", "content_block_delta",
			"content_block_stop", "message_delta", "message_stop"}
		if !slices.Equal(events, want) {
			t.Fatalf("heartbeat was not reset or stopped: %v", events)
		}
	})
}

func TestCompactionHeartbeatWriteFailure(t *testing.T) {
	for _, pending := range []bool{false, true} {
		name := "blocked read"
		if pending {
			name = "event ready during ping"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				reader, writer := io.Pipe()
				defer writer.Close()
				writeErr := errors.New("client disconnected")
				var events []string
				stream := messageStream{emit: func(name string, _ object) error {
					events = append(events, name)
					if name != "ping" {
						return nil
					}
					if pending {
						_, err := io.WriteString(writer, "data: {\"type\":\"response.completed\"}\n\n")
						if err != nil {
							t.Error(err)
						}
						synctest.Wait()
					}
					return writeErr
				}}
				done := make(chan error, 1)
				go func() { done <- translateCompactionStream(reader, &stream, time.Second) }()
				if _, err := io.WriteString(writer, "data: {\"type\":\"response.created\"}\n\n"); err != nil {
					t.Fatal(err)
				}
				if err := <-done; !errors.Is(err, writeErr) {
					t.Fatalf("expected the ping failure, got %v", err)
				}
				if _, err := writer.Write(nil); !errors.Is(err, io.ErrClosedPipe) {
					t.Fatalf("upstream reader still open: %v", err)
				}
				if !slices.Equal(events, []string{"message_start", "ping"}) {
					t.Fatalf("continued writing after client disconnect: %v", events)
				}
			})
		})
	}
}

func TestCompactionHeartbeatCanceledUpstream(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reader, writer := io.Pipe()
		defer reader.Close()
		var events []string
		stream := messageStream{emit: func(name string, _ object) error {
			events = append(events, name)
			return nil
		}}
		done := make(chan error, 1)
		go func() { done <- translateCompactionStream(reader, &stream, time.Second) }()
		if _, err := io.WriteString(writer, "data: {\"type\":\"response.created\"}\n\n"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		_ = writer.CloseWithError(context.Canceled)
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("lost cancellation: %v", err)
		}
		time.Sleep(3 * time.Second)
		synctest.Wait()
		if !slices.Equal(events, []string{"message_start"}) {
			t.Fatalf("emitted events after cancellation: %v", events)
		}
	})
}
