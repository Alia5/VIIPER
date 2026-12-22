package api

import (
	"context"
	"io"
	"log/slog"
	"net"
	"time"
)

const (
	feedbackQueueSize    = 32
	feedbackWriteTimeout = time.Second
)

// StartFeedbackWriter keeps ordered device-stream feedback writes off the USB
// request loop. The caller transfers ownership of each encoded packet to
// enqueue. A full queue or a failed write closes the stalled device stream.
func StartFeedbackWriter(ctx context.Context, conn net.Conn, logger *slog.Logger) (enqueue func([]byte), stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	pending := make(chan []byte, feedbackQueueSize)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer conn.Close() //nolint:errcheck
		if err := writeFeedback(ctx, conn, pending); err != nil && ctx.Err() == nil {
			logger.Error("failed to send device feedback", "error", err)
		}
	}()

	return func(packet []byte) {
			if ctx.Err() != nil {
				return
			}
			select {
			case pending <- packet:
			default:
				cancel()
			}
		}, func() {
			cancel()
			_ = conn.Close()
			<-done
		}
}

func writeFeedback(ctx context.Context, conn net.Conn, pending <-chan []byte) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case packet := <-pending:
			if ctx.Err() != nil {
				return nil
			}
			if err := conn.SetWriteDeadline(time.Now().Add(feedbackWriteTimeout)); err != nil {
				return err
			}
			n, err := conn.Write(packet)
			if err != nil {
				return err
			}
			if n != len(packet) {
				return io.ErrShortWrite
			}
		}
	}
}
