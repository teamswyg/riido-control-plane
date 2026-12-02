package riidoaiserver

import (
	"context"
	"errors"
	"net"
)

func retryableCommentPublication(err error) bool {
	var timeout net.Error
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		(errors.As(err, &timeout) && timeout.Timeout())
}
