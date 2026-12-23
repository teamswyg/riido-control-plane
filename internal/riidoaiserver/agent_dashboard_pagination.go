package riidoaiserver

import (
	"sort"
	"time"
)

func finishAgentDashboard(out AgentDashboardResponse, agent AgentClientRecord, activeOnly bool, start, end time.Time, completedByDay map[string]int) AgentDashboardResponse {
	if out.Current != nil {
		if agent.WorkStatus != AgentWorkStatusOffline {
			out.WorkStatus = out.Current.State
		}
		if out.Current.State == "waiting_for_user" {
			out.ConfirmationCount = 1
		}
	}
	sort.Slice(out.Queue, func(i, j int) bool { return out.Queue[i].QueuePosition < out.Queue[j].QueuePosition })
	out.WaitingCount = len(out.Queue)
	if activeOnly {
		return out
	}
	sort.Slice(out.History, func(i, j int) bool {
		left, right := out.History[i], out.History[j]
		leftTime, rightTime := left.QueuedAt, right.QueuedAt
		if left.EndedAt != nil {
			leftTime = *left.EndedAt
		}
		if right.EndedAt != nil {
			rightTime = *right.EndedAt
		}
		if !leftTime.Equal(rightTime) {
			return leftTime.After(rightTime)
		}
		return left.AssignmentID > right.AssignmentID
	})
	out.Total = len(out.History)
	lastPage := (out.Total + agentDashboardPageSize - 1) / agentDashboardPageSize
	if lastPage < 1 {
		lastPage = 1
	}
	if out.Page > lastPage {
		out.Page = lastPage
	}
	if out.Page < 1 {
		out.Page = 1
	}
	from := (out.Page - 1) * agentDashboardPageSize
	to := from + agentDashboardPageSize
	if to > out.Total {
		to = out.Total
	}
	out.History = out.History[from:to]
	out.HasNextPage = to < out.Total
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		key := day.Format("2006-01-02")
		count := completedByDay[key]
		out.Activity = append(out.Activity, AgentDashboardDay{Date: key, Completed: count})
		out.ActivityCompleted += count
		if count > 0 {
			out.ActiveDays++
		}
	}
	return out
}
