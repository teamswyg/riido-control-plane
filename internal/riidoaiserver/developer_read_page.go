package riidoaiserver

import (
	"strconv"
	"time"
)

func developerReadEnvelope(target developerReadTarget) map[string]any {
	return map[string]any{"schema_version": developerReadSchema, "workspace_id": target.workspace, "task_id": target.task, "cursor": strconv.Itoa(target.page), "fetched_at": time.Now().UTC()}
}

func developerReadPage(total, page int) (start, end int, next string) {
	start = min(page*50, total)
	end = min(start+50, total)
	if end < total {
		next = strconv.Itoa(page + 1)
	}
	return start, end, next
}
