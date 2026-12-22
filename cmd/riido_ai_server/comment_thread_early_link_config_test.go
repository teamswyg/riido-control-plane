package main

import "testing"

func TestCommentThreadEarlyLinkDefaultsOff(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{{"", false}, {"true", true}, {"off", false}} {
		t.Setenv(envCommentThreadEarlyLink, tc.value)
		config, err := withCommentThreadEarlyLink(runtimeConfig{}, nil)
		if err != nil || config.CommentThreadEarlyLink != tc.want {
			t.Fatalf("%q: %v %v", tc.value, config.CommentThreadEarlyLink, err)
		}
	}
	t.Setenv(envCommentThreadEarlyLink, "maybe")
	if _, err := withCommentThreadEarlyLink(runtimeConfig{}, nil); err == nil {
		t.Fatal("invalid value accepted")
	}
}
