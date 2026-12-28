package chatgpt

import (
	"io"
	"time"
)

// translateCompactionStream keeps an open Claude stream alive while OpenAI
// processes a long history. Only the handler goroutine writes to the client.
func translateCompactionStream(body io.ReadCloser, stream *messageStream, interval time.Duration) error {
	emit := stream.emit
	if emit == nil || interval <= 0 {
		return translateStream(body, stream)
	}

	type event struct {
		name string
		data object
	}
	events := make(chan event)
	written := make(chan error)
	done := make(chan error)
	stream.emit = func(name string, data object) error {
		events <- event{name, data}
		// The translator can reuse the event's content block after emit returns.
		return <-written
	}
	defer func() { stream.emit = emit }()
	go func() { done <- translateStream(body, stream) }()

	var timer *time.Timer
	var idle <-chan time.Time
	var pingErr error
	for {
		select {
		case err := <-done:
			if pingErr != nil {
				return pingErr
			}
			return err
		case e := <-events:
			err := pingErr
			if err == nil {
				err = emit(e.name, e.data)
			}
			written <- err
			if err != nil || e.name == "message_stop" {
				return <-done
			}
			if e.name == "message_start" {
				timer = time.NewTimer(interval)
				defer timer.Stop()
				idle = timer.C
				continue
			}
		case <-idle:
			pingErr = emit("ping", object{"type": "ping"})
			if pingErr != nil {
				// Unblock Read. An already decoded event may still need a reply.
				_ = body.Close()
				continue
			}
		}
		if timer != nil {
			timer.Reset(interval)
		}
	}
}
