package html

import (
	"bytes"
	"context"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/domonda/go-errs"

	"unger.software/go-mx"
)

// DOCTYPE is the HTML5 document type declaration `<!DOCTYPE html>` that
// must precede the root <html> element of a full document.
const DOCTYPE Raw = `<!DOCTYPE html>`

type documentScriptKey struct{}

type documentScripts struct {
	mu      sync.Mutex
	sources []string
}

// Collect definitions until the end of the body so an inert template
// cannot consume the only copy of a shared script.
func (scripts *documentScripts) Render(ctx context.Context, w mx.Writer) error {
	scripts.mu.Lock()
	sources := slices.Clone(scripts.sources)
	scripts.mu.Unlock()
	for _, source := range sources {
		if err := ScriptJS(source).Render(ctx, w); err != nil {
			return err
		}
	}
	return nil
}

// ScriptJSOnce renders trusted JavaScript once at the end of the body
// of a Document, in first-use order. Outside a Document each fragment carries its own script.
// Use this for shared definitions, never per-instance initialization.
// The same trusted-source restrictions as ScriptJS apply.
func ScriptJSOnce(source string) mx.Component {
	return mx.ComponentFunc(func(ctx context.Context, w mx.Writer) error {
		if scripts, ok := ctx.Value(documentScriptKey{}).(*documentScripts); ok {
			scripts.mu.Lock()
			if !slices.Contains(scripts.sources, source) {
				scripts.sources = append(scripts.sources, source)
			}
			scripts.mu.Unlock()
			return nil
		}
		return ScriptJS(source).Render(ctx, w)
	})
}

// Document is a Component for a complete HTML5 page. It renders the
// DOCTYPE, an <html> root, a <head> assembled from the metadata fields,
// and a <body> holding BodyChildren. The head always starts with
// <meta charset="UTF-8">, followed by the fields in their declaration
// order, from Title to HeadCustom.
type Document struct {
	// Lang sets the lang attribute of the <html> root, the language of
	// the whole page. The empty string omits the attribute, rendering the
	// bare <html> tag as before. Setting it is the fix for WCAG 3.1.1
	// (Language of Page): a screen reader needs it to pick pronunciation
	// rules and browsers need it to offer translation. The value must be a
	// BCP 47 tag charset ([A-Za-z]{1,8}(-[A-Za-z0-9]{1,8})*, e.g. "de" or
	// "de-AT"); an invalid value is rejected by Render rather than escaped
	// into markup, so a caller mistake surfaces instead of silently
	// mangling the tag. NewDocument sets it from a lang attribute among its
	// body arguments rather than putting that on <body>.
	Lang string
	// HTMLAttribs are extra attributes of the <html> root, rendered after
	// lang in the order given, for example Class("no-js") or a data-
	// attribute a theme script reads. They are written by a copy of the
	// CheckedWriter the page renders to (a default CheckedWriter for any
	// other Writer), so names are checked and values escaped and quoted
	// as on any element; an empty value renders as name="". An
	// attribute named "lang" (in any letter case) is refused by Render with
	// an error, because Lang is the one way to set it; so are a nil entry
	// (also a typed nil, see mx.IsNilAttrib) and a duplicate name, also one differing only in letter case.
	HTMLAttribs []mx.Attrib

	// Title is the text of the <title> element, escaped as any text. The
	// empty string omits the element.
	Title string
	// Meta holds the <meta name="…" content="…"> elements of the head,
	// keyed by name, for example "description" or "viewport". They are
	// rendered sorted by name, so the output does not depend on map order,
	// and both name and content are escaped as attribute values.
	Meta map[string]string
	// MetaProperty holds the <meta property="…" content="…"> elements of
	// the head, keyed by property, as Open Graph uses them ("og:title",
	// "og:url"). They follow Meta, sorted by property, escaped as Meta.
	MetaProperty map[string]string
	// Stylesheets are the href URLs of the <link rel="stylesheet">
	// elements, rendered in the order given after the meta elements,
	// so a later stylesheet overrides an earlier one in the cascade.
	Stylesheets []string
	// Style is CSS for an inline <style> element after Stylesheets, so it
	// overrides them. The empty string omits the element. It is written
	// unescaped, as CSS must be, so it must not come from untrusted input:
	// a "</style>" inside it would end the element.
	Style string
	// HeadCustom is any further head content, rendered last in <head>,
	// after Style: scripts, JSON-LD, favicons, canonical links and the
	// like. Several components can be passed as mx.Components; nil adds
	// nothing.
	HeadCustom mx.Component

	// BodyAttribs are the attributes of <body>, for example the classes,
	// id and data- attributes a site theme's CSS selects on. They are
	// rendered through the normal element path, exactly as the attributes
	// of any other element. Render refuses a nil entry (also a typed nil,
	// see mx.IsNilAttrib), an invalid name and
	// a duplicate name, also one differing only in letter case, before
	// writing anything.
	BodyAttribs []mx.Attrib
	// BodyChildren are the children of <body>, the content of the page,
	// as BodyAttribs are its attributes: Render builds the <body> element
	// from the two, so BodyChildren must not be a Body element, which would
	// render a second <body> nested in the first. NewDocument fills it from
	// its body arguments, sorting attributes among them into BodyAttribs (a
	// lang attribute into Lang); a single child is mx.Components{child}. A
	// nil or empty BodyChildren renders an empty <body>.
	BodyChildren mx.Components

	// bodyAttribsFromArgs is set by NewDocument when it put attribute
	// arguments into BodyAttribs, so Render's errors about them can say so
	// to a caller who never named the field.
	bodyAttribsFromArgs bool
}

// langTagRegexp matches the BCP 47 language-tag charset
// [A-Za-z]{1,8}(-[A-Za-z0-9]{1,8})*. It is intentionally a charset check,
// not a registry validation: a tag matching it can only contain ASCII
// letters, digits and hyphens, so it is injection-proof by construction
// and cannot break out of the double-quoted lang attribute value.
var langTagRegexp = regexp.MustCompile(`^[A-Za-z]{1,8}(-[A-Za-z0-9]{1,8})*$`)

// ValidLangTag reports whether tag matches the BCP 47 language-tag charset,
// the check Document.Lang is rendered with. Every tag passing it is safe to
// put into an attribute value or a quoted header parameter as is.
func ValidLangTag(tag string) bool {
	return langTagRegexp.MatchString(tag)
}

// NewDocument returns a Document with the given <title> whose body
// arguments are sorted into BodyAttribs and BodyChildren by
// mx.AsAttribsOrComponent, as mx.NewElement sorts its arguments, with three
// exceptions:
//
//   - An mx.Component is always a child, even one that also converts to
//     attributes (an mx.AttribProvider, a struct with attr tags), as Render
//     treats BodyChildren.
//   - A nil mx.Attrib among the attributes of an argument (also a typed
//     nil, see mx.IsNilAttrib) is left out, as a nil argument is, rather
//     than kept for Render to refuse.
//   - A lang attribute, such as Lang("de"), sets Document.Lang, the
//     language of the whole page on the <html> root, instead of <body>.
//     NewDocument has no render context, so only the static value of an
//     mx.Attribute or mx.ConstAttrib can be moved there. Any other lang
//     attribute, and every one after the first, is replaced in BodyAttribs
//     by an mx.ErrAttrib (an mx.ErrAttrib is kept as is), so Render
//     returns its error when it writes <body>. Only the first of these
//     errors is kept, the later lang attributes are left out: BodyAttribs
//     never holds two lang attributes, which Render would report as a
//     duplicate instead of their error.
//
// Pass the attributes first, then the children. Without children
// BodyChildren is nil, as for a Document literal.
//
// NewDocument is for a page that needs only a title, a body and possibly a
// lang argument: when further fields such as Meta, Stylesheets or HeadCustom
// are set, write a Document literal instead of assigning them to the result.
func NewDocument(title string, body ...any) *Document {
	document := &Document{Title: title}
	langSet := false   // Document.Lang is set
	langError := false // BodyAttribs holds a lang error
	for _, b := range body {
		if c, ok := b.(mx.Component); ok {
			document.BodyChildren = append(document.BodyChildren, c)
			continue
		}
		attribs, child := mx.AsAttribsOrComponent(b)
		if child != nil {
			document.BodyChildren = append(document.BodyChildren, child)
		}
		for _, a := range attribs {
			if mx.IsNilAttrib(a) {
				continue
			}
			// Special handling of lang attributes
			if strings.EqualFold(a.AttribName(), "lang") {
				switch a.(type) {
				case mx.ErrAttrib:
					// Keeps its own error.
				case mx.Attribute, mx.ConstAttrib:
					if !langSet {
						// Their value ignores the context and never fails.
						document.Lang, _ = a.AttribValue(context.Background())
						langSet = true
						continue
					}
					a = mx.ErrAttribf(a.AttribName(), "html.NewDocument got more than one lang attribute")
				default:
					a = mx.ErrAttribf(a.AttribName(), "html.NewDocument can move only an mx.Attribute or mx.ConstAttrib lang to Document.Lang, got %T: set Document.Lang instead", a)
				}
				if langError {
					// Render reports the first lang error, not a duplicate.
					continue
				}
				langError = true
			}
			document.BodyAttribs = append(document.BodyAttribs, a)
			document.bodyAttribsFromArgs = true
		}
	}
	return document
}

// Render writes the complete HTML page to w, implementing the
// mx.Component interface. An invalid Lang, any invalid HTMLAttribs entry
// and a nil, invalid or duplicate BodyAttribs name return an error before
// anything is written. A BodyAttribs value that fails returns its error
// when <body> is written, after the <head>, as on any element: values can
// depend on ctx, so they are computed only once, while writing.
func (d *Document) Render(ctx context.Context, w mx.Writer) error {
	scripts := new(documentScripts)
	ctx = context.WithValue(ctx, documentScriptKey{}, scripts)
	hint := ""
	if d.bodyAttribsFromArgs {
		// The caller may never have named the field, so say where its
		// value came from. A nil entry gets no hint: NewDocument leaves nil out.
		hint = " (NewDocument puts its attribute arguments there)"
	}
	err := checkAttribNames("BodyAttribs", hint, d.BodyAttribs)
	if err != nil {
		return err
	}
	htmlOpen, err := d.htmlStartTag(ctx, w)
	if err != nil {
		return err
	}
	return mx.Components{
		DOCTYPE,
		htmlOpen,
		Head(
			Meta(CharSet("UTF-8")),
			If(d.Title != "", TitleElem(d.Title)),
			ForEach(slices.Sorted(maps.Keys(d.Meta)),
				func(name string) *mx.Element {
					return Meta(Name(name), ContentAttr(d.Meta[name]))
				},
			),
			ForEach(slices.Sorted(maps.Keys(d.MetaProperty)),
				func(property string) *mx.Element {
					return Meta(Attrib("property", property), ContentAttr(d.MetaProperty[property]))
				},
			),
			ForEach(d.Stylesheets,
				func(href string) *mx.Element {
					return Link(Rel("stylesheet"), HRef(href))
				},
			),
			If(d.Style != "", StyleElem(d.Style)),
			d.HeadCustom,
		),
		// Built directly rather than with Body(…), which would sort its
		// arguments into attributes and children and so turn a BodyChildren
		// that also converts to attributes (an mx.AttribProvider, a struct
		// with attr tags) into attributes of <body>. Children is never nil,
		// which would make <body> a void element without </body>.
		&mx.Element{
			Name:     "body",
			Attribs:  d.BodyAttribs,
			Children: append(slices.Clip(d.BodyChildren), scripts),
		},
		Raw("\n</html>"),
	}.Render(ctx, w)
}

// htmlStartTag returns the <html> start tag as Raw, so the element writer
// does not close it: the matching "</html>" is written separately.
//
// Without HTMLAttribs the tag is a constant, "<html>" or, for a Lang that
// passes ValidLangTag (whose charset admits no attribute-breaking
// characters), "<html lang=\"…\">", byte-for-byte as before the field
// existed. With HTMLAttribs the attributes are written by a scratch copy of
// w's own CheckedWriter (a default one if w is another Writer), so the
// root's attributes get the same name check, value escaping and quote style
// as those of every other element; only indentation is turned off, because
// the tag is the root and the indentation of the elements in it is w's.
func (d *Document) htmlStartTag(ctx context.Context, w mx.Writer) (Raw, error) {
	if d.Lang != "" && !ValidLangTag(d.Lang) {
		return "", errs.Errorf("html.Document.Lang %q is not a valid BCP 47 language tag", d.Lang)
	}
	if len(d.HTMLAttribs) == 0 {
		if d.Lang == "" {
			return "\n<html>", nil
		}
		return Raw("\n<html lang=\"" + d.Lang + "\">"), nil
	}

	err := checkAttribNames("HTMLAttribs", "", d.HTMLAttribs)
	if err != nil {
		return "", err
	}
	for i, a := range d.HTMLAttribs {
		// HTML attribute names are case-insensitive, so "LANG" would
		// give the root a second lang attribute just like "lang".
		if strings.EqualFold(a.AttribName(), "lang") {
			return "", errs.Errorf("html.Document.HTMLAttribs[%d] sets %q, use Document.Lang instead", i, a.AttribName())
		}
	}

	var b strings.Builder
	b.WriteByte('\n')
	var tw *mx.CheckedWriter
	if cw, ok := w.(*mx.CheckedWriter); ok {
		tw = cw.Clone(&b).WithIndent("", "")
	} else {
		tw = mx.NewCheckedWriter(&b)
	}
	err = tw.BeginElement("html")
	if err != nil {
		return "", err
	}
	if d.Lang != "" {
		err = tw.Attribute("lang", d.Lang)
		if err != nil {
			return "", err
		}
	}
	for _, a := range d.HTMLAttribs {
		value, err := a.AttribValue(ctx)
		if err != nil {
			return "", err
		}
		err = tw.Attribute(a.AttribName(), value)
		if err != nil {
			return "", err
		}
	}
	err = tw.CloseElementStartTag()
	if err != nil {
		return "", err
	}
	return Raw(b.String()), nil
}

// checkAttribNames returns an error naming the Document field if attribs
// holds a nil Attrib, or one also followed by hint for a name
// mx.ValidateAttribName rejects or two names that differ only in letter
// case. The writer refuses invalid names and exact
// duplicates too, but only once it writes the element, after the <head>;
// checked here, they stop Render before anything is written. HTML attribute
// names are case-insensitive, so "class" and "CLASS" are two class
// attributes to a browser.
func checkAttribNames(field, hint string, attribs []mx.Attrib) error {
	for i, a := range attribs {
		if mx.IsNilAttrib(a) {
			// No hint: NewDocument never puts a nil Attrib there.
			return errs.Errorf("html.Document.%s[%d] is nil", field, i)
		}
		if err := mx.ValidateAttribName(a.AttribName()); err != nil {
			return errs.Errorf("html.Document.%s[%d]%s: %w", field, i, hint, err)
		}
		for _, prev := range attribs[:i] {
			if strings.EqualFold(prev.AttribName(), a.AttribName()) {
				return errs.Errorf("duplicate attribute %s in html.Document.%s%s", a.AttribName(), field, hint)
			}
		}
	}
	return nil
}

// Serve starts an HTTP server on addr that responds with this document
// for every request. It blocks until the server stops.
func (d *Document) Serve(addr string) error {
	return Serve(addr, d)
}

var _ http.Handler = new(Document)

// ServeHTTP renders the document and writes it as an HTML response,
// implementing http.Handler. On a render error it responds with a
// generic 500 status via mx.RespondNonContextError.
func (d *Document) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	buf := bytes.NewBuffer(nil)
	writer := mx.NewCheckedWriter(buf).WithIndent("", "  ")
	err := d.Render(request.Context(), writer)
	if err != nil {
		mx.RespondNonContextError(response, request, err)
		return
	}
	response.Header().Set("Content-Type", mx.ContentTypeHTML)
	response.Write(buf.Bytes())
}
