package main

const envCommentThreadEarlyLink = "RIIDO_AI_SERVER_COMMENT_THREAD_EARLY_LINK"

// withCommentThreadEarlyLink enables the RIID-9389 link that places an Agent's
// first runtime update inside its comment. It defaults to off: a replica that
// predates this version would treat an early-linked thread as already published.
func withCommentThreadEarlyLink(config runtimeConfig, err error) (runtimeConfig, error) {
	if err != nil {
		return runtimeConfig{}, err
	}
	if config.CommentThreadEarlyLink, err = envOptionalBool(envCommentThreadEarlyLink); err != nil {
		return runtimeConfig{}, err
	}
	return config, nil
}
