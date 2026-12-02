package riidoaiserver

import "strings"

func savedProgressDecodeCases() []string {
	return []string{
		`null`, `{}`, `{"thread_id":"thread","task_id":"task","agent_id":"agent","assignment_id":"run"}`,
		`{"lines":null}`, `{"lines":[]}`, `{"lines":[null]}`, `{"lines":[{}]}`,
		`{"lines":[{"seq":1,"message":"raw","display_message":"  saved  "}]}`,
		`{"lines":[{"seq":1,"message_code":1103,"message_key":"tool.running","message_args":{"description":"checking"},"observed_at":"2026-12-02T00:00:00Z","display_message":"saved"}]}`,
		`{"lines":[{"display_message":"` + strings.Repeat("가", 180) + `"}]}`,
		`{"lines":[{"display_message":"` + strings.Repeat("가", 181) + `"}]}`,
		`{"lines":[{"display_message":"one\ntwo"}]}`,
		`{"lines":[{"display_message":"  one\r\n  "}]}`,
		`{"lines":[{"display_message":"saved"}],"lines":[{}]}`,
		`{"lines":[{"display_message":"saved"}],"LINES":[null]}`,
		`{"lines":[{"display_message":"saved"}],"lines":[{"display_message":null}]}`,
		`{"lines":[{"display_message":"first"},{"display_message":"second"}],"lines":[{"display_message":"third"}],"lines":[{},{}]}`,
		`{"lines":[{"seq":7,"message":"first","message_args":{"old":"value"},"display_message":"saved"}],"lines":[{}]}`,
		`{"lines":[{"seq":7},{"seq":9,"message":"tail","display_message":"second"}],"lines":[{}],"lines":[{},{}]}`,
		`{"lines":[{"seq":7,"observed_at":"2026-12-02T00:00:00Z","display_message":"saved"}],"lines":[null]}`,
		`{"lines":[{"display_message":"saved"}],"lines":[],"lines":[{}]}`,
		`{"lines":[{"display_message":"saved"}],"lines":null,"lines":[{}]}`,
		`{"\u006cines":[{"DISPLAY_MESSAGE":"saved","message":"raw"}]}`,
		`{"ignored":{"display_message":42},"lines":[]}`,
		`{"lines":[{"display_message":true}],"lines":null}`,
		`{"lines":[{"display_message":{}}]}`,
		`{"lines":[{"display_message":[]}]}`,
		`{"lines":[{"seq":"wrong"}]}`,
		`{"lines":[{"message_args":{"description":12}}]}`,
		`{"lines":[{"observed_at":"not-a-time"}]}`,
		`{"lines":[{"display_message":42},{"observed_at":"not-a-time"}]}`,
		`{"lines":[{"display_message":42}],"lines":[{"seq":"wrong"}]}`,
		`{"lines":[{"display_message":42}],"lines":[]}`,
		`{"lines":[17]}`, `{"lines":17}`, `{"lines":{}}`, `{"lines":"wrong"}`,
		`{"lines":[`, `[]`, `17`,
	}
}
