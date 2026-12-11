---
title: The public knowledge layer
---

# The public knowledge layer

A page is read by more than browsers. Search engines want a canonical URL and
the page's translations; AI agents do better with Markdown than with layout and
scripts, and look for an `llms.txt` index or an MCP endpoint; rich results need
schema.org structured data. go-mx derives all of that from the same
[`web.Site`](https://pkg.go.dev/unger.software/go-mx/web) and its pages, so
every surface publishes the same facts.

**One rule decides what is public:** `Page.Indexable()` — published, not
scheduled, not marked `NoIndex`. The sitemap, the `llms.txt` helper and the MCP
tools list only pages it is true for. Everything here is generic; whatever
needs to know what a site sells (prices, offerings, opening hours) is the
site's own code, added through the extension points below.

## The pieces

| Piece | What it gives a page or a site |
|-------|--------------------------------|
| `Page.Alternates` | Translations and other formats, emitted by `Site.AddPageMetadata` (`<link>` and `og:locale:alternate`) and `Site.PageHeaders` (`Link` headers) from one list. Translations include the page's own language (`Page.Lang`, else `Site.Lang`), and `Site.DefaultLang` adds `x-default` when a version in that language exists. |
| Markdown alternates | `Site.MarkdownAlternate` turns a Markdown-backed page into a standalone document (metadata header, custom `Sections`, source). `MarkdownPath` returns its site-relative path (`/en/faq` → `/en/faq.md`), `Site.MarkdownAlternateURL` its absolute URL, `Site.ServeMarkdown` / `Site.ServeMarkdownDocument` serve it, and `AcceptsMarkdown` distinguishes clients requesting Markdown from browsers. |
| `web.LLMsTxt` | A validated [llms.txt](https://llmstxt.org) index. `Site.LLMsTxt` lists the Markdown alternates of all public pages that have a Markdown source, grouped by `Page.Type`. |
| `html.JSONLD` | A `<script type="application/ld+json">` element safe for untrusted values. |
| `web/schemaorg` | Typed schema.org values (`Organization`, `Person`, `WebPage`, `FAQPage`, `Event`, `Offer`, …) with integer-cent prices via `schemaorg.Price`. |
| `mcp` module | Public pages exposed as read-only MCP tools (`search_pages`, `list_pages`, `get_page`) on an MCP server you own, plus `GuardHandler`. See the [mcp README](https://github.com/ungerik/go-mx/blob/main/mcp/README.md). |

## Wiring a site

The site's pages carry their language and alternates:

```go
page := &web.Page{
    Path:  "/en/faq",
    Lang:  "en",
    Title: "FAQ",
    Alternates: []web.Alternate{
        {HrefLang: "de", Path: "/de/faq"},
        {Type: "text/markdown", Path: "/en/faq.md"},
    },
    // ... Published, ContentType: mx.ContentTypeMarkdown, Content: source
}
```

A `GlobPageSource` reads `lang` from front matter and keeps the full front
matter (including any custom fields) in `Page.FrontMatter`; alternates are up
to the source, since only it knows which pages translate each other.

The `Site` registers `robots.txt` and the sitemap automatically. Serving
`llms.txt` and Markdown alternates is opt-in: set `LLMsTxtOptions` and
`MarkdownAlternates` to let `RegisterRoutes` mount them (as below for
`llms.txt`), or wire Markdown routes yourself when you need content negotiation
with `AcceptsMarkdown`, custom revision ETags, or extra `Sections`. (To serve
`llms.txt` from your own route — for example, to cache it — use
`site.ServeLLMsTxt`.) The MCP endpoint is always wired explicitly:

```go
site := &web.Site{
    BaseURL:        "https://example.com",
    Title:          "Example",
    Description:    "What the site is about.",
    Lang:           "en",
    DefaultLang:    "en",
    Sources:        []web.PageSource{pages},
    LLMsTxtOptions: &web.LLMsTxtOptions{}, // RegisterRoutes serves /llms.txt
}
mux := http.NewServeMux()
if err := site.RegisterRoutes(mux); err != nil {
    log.Fatal(err)
}

mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
    page := findPage(r.URL.Path) // the site's own lookup, by page or .md path
    if page == nil || !page.IsPublished() { // drafts/scheduled 404; published NoIndex stays reachable with noindex
        http.NotFound(w, r)
        return
    }
    // Both answers under the page's URL depend on the Accept header, so a
    // cache has to keep them apart: the HTML response needs Vary too.
    w.Header().Add("Vary", "Accept")
    // The same page as Markdown, at its .md URL or for a client asking for
    // it — if it has a Markdown source; otherwise ServeMarkdown answers 404.
    hasMarkdown := page.HasMarkdownSource()
    if strings.HasSuffix(r.URL.Path, ".md") || (hasMarkdown && web.AcceptsMarkdown(r)) {
        site.ServeMarkdown(w, r, page, revision(page), page.LastModified())
        return
    }

    header, err := site.PageHeaders(page)
    if err != nil {
        mx.RespondNonContextError(w, r, err)
        return
    }
    for _, link := range header.Values("Link") {
        w.Header().Add("Link", link)
    }
    doc, err := site.RenderPage(r.Context(), page)
    if err != nil {
        mx.RespondNonContextError(w, r, err)
        return
    }
    org := schemaorg.NewOrganization(site.Title)
    org.URL = site.BaseURL
    doc.HeadCustom = mx.Components{doc.HeadCustom, html.JSONLD(org)}
    doc.ServeHTTP(w, r)
})
```

`site.RenderPage` adds the canonical link and the alternates to the head;
`PageHeaders` puts the same links on the response. `ServeMarkdown` marks its
response with a canonical `Link` back to the HTML page, so search engines
index the page, not its Markdown copy. Because the page's own URL answers
with HTML or Markdown depending on the `Accept` header, both responses carry
`Vary: Accept`, so a cache neither hands the Markdown to a browser nor the
HTML to an agent that asked for Markdown. `ServeMarkdown` adds it itself
unless the handler already did. Not every CDN honors `Vary` for HTML; behind
one that does not, link agents to the `.md` URL rather than relying on
negotiation under the page's own URL.

`ServeMarkdown` serves the alternate as the page has it. Facts only the site
knows, like the dates and prices of an offering or its opening hours, go into
the alternate as `Sections`: build it with `MarkdownAlternate`, append them,
and serve the result with `ServeMarkdownDocument`, which writes the same
headers as `ServeMarkdown`. In the handler above:

```go
if strings.HasSuffix(r.URL.Path, ".md") || (hasMarkdown && web.AcceptsMarkdown(r)) {
    if !hasMarkdown {
        http.NotFound(w, r) // what ServeMarkdown would have answered
        return
    }
    doc, err := site.MarkdownAlternate(page)
    if err != nil {
        mx.RespondNonContextError(w, r, err)
        return
    }
    doc.Sections = append(doc.Sections, web.MarkdownSection{
        Title: "Opening hours",
        Body:  openingHours(page), // the site's own data, as Markdown
    })
    // The sections change without the page, so the tag is a hash of the
    // whole document, and the zero time leaves out Last-Modified, which
    // would let a client keep outdated opening hours.
    sum := sha256.Sum256(doc.Bytes())
    site.ServeMarkdownDocument(w, r, page, doc, hex.EncodeToString(sum[:16]), time.Time{})
    return
}
```

Headers the handler set before, like `Cache-Control`, are left as they are.

The MCP endpoint goes on the same mux; the
[mcp README](https://github.com/ungerik/go-mx/blob/main/mcp/README.md) shows the
wiring and how to add the site's own tools next to the page tools.
