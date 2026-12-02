package riidoaiserver

import "net/http"

func toolApprovalErrorResponse(err error) (int, string) {
	status, message := agentEventErrorResponse(err)
	switch status {
	case http.StatusServiceUnavailable:
		message = "tool approval persistence unavailable; retry same request"
	case http.StatusGatewayTimeout:
		message = "tool approval persistence timed out; retry same request"
	case http.StatusRequestTimeout:
		message = "tool approval request cancelled; retry same request"
	}
	return status, message
}
