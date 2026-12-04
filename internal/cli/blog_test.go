// Copyright 2026 datpaq. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"strings"
	"testing"
)

func TestBlogPostsLimitOutOfRangeFailsLocally(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, limit := range []string{"0", "101"} {
		_, _, requests, err := runAPICommand(t, `{}`, "blog", "posts", "--limit", limit, "--agent")
		if err == nil || ExitCode(err) != 2 {
			t.Fatalf("--limit %s: want usage error (exit 2), got %v (exit %d)", limit, err, ExitCode(err))
		}
		if len(requests) != 0 {
			t.Fatalf("--limit %s: sent %d request(s), want none", limit, len(requests))
		}
	}
	_, _, requests, err := runAPICommand(t, `{"posts":[]}`, "blog", "posts", "--limit", "100", "--agent")
	if err != nil || len(requests) != 1 || !strings.Contains(requests[0].Path, "limit=100") {
		t.Fatalf("--limit 100: err=%v requests=%+v", err, requests)
	}
}

func TestDeclaredSpecEmitsRangeAndNotFound(t *testing.T) {
	var g APIGroup
	for _, x := range DeclaredAPIGroups() {
		if x.Name == "blog" {
			g = x
		}
	}
	out := map[string]string{}
	for _, ep := range g.Endpoints {
		var b strings.Builder
		writeSpecOperation(&b, g.Name, ep)
		out[ep.Name] = b.String()
	}
	for _, want := range []string{"minimum: 1", "maximum: 100", "minimum: 0"} {
		if !strings.Contains(out["posts"], want) {
			t.Errorf("posts spec missing %q", want)
		}
	}
	if strings.Contains(out["posts"], `"404"`) {
		t.Error("posts spec should not document 404")
	}
	if !strings.Contains(out["get"], `"404":`) {
		t.Error("get spec missing 404 response")
	}
}
