// Copyright 2026 datpaq. Licensed under Apache-2.0. See LICENSE.
// Local patch: ProApi blog service.
// Skipped: the ?format=markdown / Accept: text/markdown variant of GET
// /posts/{slug}; the JSON response already carries the markdown body in
// post.content, and the client expects JSON bodies.

package cli

func init() {
	registerDeclaredAPI(APIGroup{
		Name:  "blog",
		Short: "Read the latest posts from the datpaq blog",
		Endpoints: []APIEndpoint{
			{Name: "posts", Short: "List published blog posts, newest first", Method: "GET", Path: "/blog/posts",
				Params: []APIParam{
					{Flag: "limit", Type: "int", Usage: "Posts to return (1-100, default 20)", Example: "5"},
					{Flag: "offset", Type: "int", Usage: "Posts to skip, for paging", Example: "0"},
				}},
			{Name: "post", Short: "Get one published post (markdown in post.content)", Method: "GET", Path: "/blog/posts/{slug}",
				Params: []APIParam{
					{Flag: "slug", In: "path", Usage: "Post slug from `datpaq blog posts`", Example: "agentic-infrastructure-where-it-stands-and-where-datpaq-fits"},
				}},
		},
	})
}
