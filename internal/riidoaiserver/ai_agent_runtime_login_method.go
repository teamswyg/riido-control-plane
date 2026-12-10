package riidoaiserver

// RuntimeLoginMethod tells the client how a user can restore provider login.
// "desktop-app": only the desktop app's bundled helper is installed, so sign in
// through the app/web. "cli": a standalone CLI is installed (run its login).
type RuntimeLoginMethod string

const (
	RuntimeLoginMethodDesktopApp RuntimeLoginMethod = "desktop-app"
	RuntimeLoginMethodCLI        RuntimeLoginMethod = "cli"
)

func normalizeRuntimeLoginMethod(value RuntimeLoginMethod) RuntimeLoginMethod {
	switch value {
	case RuntimeLoginMethodDesktopApp, RuntimeLoginMethodCLI:
		return value
	default:
		return ""
	}
}
