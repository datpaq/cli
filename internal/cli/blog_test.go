// Copyright 2026 datpaq. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"encoding/json"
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

func TestRenderBlogPostsTable(t *testing.T) {
	var b strings.Builder
	data := `{"posts":[{"title":"Datpaq for Power BI — Because Data Still Has to Get There and More Words","slug":"power-bi","publishedAt":"2026-11-07T10:00:00.000Z"}],"total":12,"offset":0}`
	if err := renderBlogPosts(&b, json.RawMessage(data)); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{"DATE", "TITLE", "SLUG", "2026-11-07", "power-bi", "…", "Showing 1-1 of 12"} {
		if !strings.Contains(out, want) {
			t.Errorf("table missing %q:\n%s", want, out)
		}
	}
}

func TestRenderBlogPost(t *testing.T) {
	var b strings.Builder
	data := `{"post":{"title":"Hello","slug":"hello","publishedAt":"2026-11-30T19:50:00.000Z","authorName":"Ada","categoryName":"Blog","content":"# Hi\n\nBody"}}`
	if err := renderBlogPost(&b, json.RawMessage(data)); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{"Hello", "2026-11-30 · Ada · Blog", "https://datpaq.com/blog/hello", "# Hi\n\nBody"} {
		if !strings.Contains(out, want) {
			t.Errorf("post view missing %q:\n%s", want, out)
		}
	}
}

func TestBlogPostsLatestFetchesNewestBySlug(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	body := `{"posts":[{"slug":"newest-post","title":"Newest"}],"post":{"slug":"newest-post","title":"Newest","content":"text"}}`
	stdout, _, requests, err := runAPICommand(t, body, "blog", "posts", "latest", "--agent")
	if err != nil {
		t.Fatalf("latest: %v", err)
	}
	if len(requests) != 2 || requests[0].Path != "/blog/posts?limit=1" || requests[1].Path != "/blog/posts/newest-post" {
		t.Fatalf("requests = %+v", requests)
	}
	if !strings.Contains(stdout, `"content": "text"`) {
		t.Errorf("stdout missing post content:\n%s", stdout)
	}
}

func TestBlogPostsLatestNoPosts(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_, _, requests, err := runAPICommand(t, `{"posts":[]}`, "blog", "posts", "latest", "--agent")
	if ExitCode(err) != 3 || len(requests) != 1 {
		t.Fatalf("want not-found exit 3 after 1 request, got err=%v exit=%d requests=%d", err, ExitCode(err), len(requests))
	}
}
