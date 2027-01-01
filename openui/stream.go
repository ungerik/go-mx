package openui

import (
	"context"
	"iter"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	oui "github.com/Aniket-508/openui-go/openui-lang"

	"unger.software/go-mx"
)

// maxProgramBytes bounds the text of a program. The text of a long answer is
// a few kilobytes.
const maxProgramBytes = 1 << 20

// DefaultFrameInterval is the shortest time between two frames of
// [Stream.SendSSE] when [Stream.FrameInterval] is not set.
const DefaultFrameInterval = 100 * time.Millisecond

// Stream renders one program while a model writes it. Make one with
// [Library.NewStream] per answer. It is not safe for concurrent use.
type Stream struct {
	// FrameInterval is the shortest time between two frames of
	// [Stream.SendSSE], which bounds how often the program is parsed and the
	// whole interface rendered and sent. 0 uses [DefaultFrameInterval], a negative value
	// sends a frame for every chunk that changes something.
	FrameInterval time.Duration

	lib      *Library
	parser   *oui.Stream
	runtime  *oui.Runtime
	program  *oui.Program
	text     strings.Builder
	cutOff   bool
	ended    bool
	stale    bool // the program changed since the last frame
	lastGood map[string]string
	reported map[string]bool
	markup   string
	frame    mx.Component
	rendered []Problem // of the last frame

	// The rest is only used by a stream of a Handler. state is what the user
	// did to a stored answer, and failed holds the forms that broke a rule when
	// they were sent last.
	handler  *Handler
	answerID string
	state    *oui.Map
	failed   []string
	actions  []*actionState // of the last frame
	fields   []*fieldState
	events   []oui.Event // since the last call of act
}

// NewStream returns a stream for one answer of a model.
func (l *Library) NewStream() *Stream {
	return &Stream{
		lib:      l,
		parser:   oui.NewStream(l.lang),
		runtime:  oui.NewRuntime(l.lang),
		lastGood: make(map[string]string),
		reported: make(map[string]bool),
	}
}

// Push adds the next part of the program, cut anywhere. After [Stream.End] it
// does nothing.
func (s *Stream) Push(chunk string) {
	if s.ended || s.cutOff || chunk == "" {
		return
	}
	if room := maxProgramBytes - s.text.Len(); len(chunk) > room {
		s.cutOff = true
		for room > 0 && !utf8.RuneStart(chunk[room]) {
			room--
		}
		chunk = chunk[:room]
	}
	s.text.WriteString(chunk)
	s.program = s.parser.Push(chunk)
	s.stale = true
}

// End tells the stream that the program is complete.
func (s *Stream) End() {
	if s.ended {
		return
	}
	s.ended = true
	s.stale = true
	s.lastGood = nil
	s.program = s.parser.End()
	s.run(s.runtime.SetProgram(s.program, true))
	if s.state != nil {
		s.run(s.runtime.Restore(s.state, nil))
	}
	// Ending the stream starts the program's queries.
	s.run(s.runtime.EndStream())
	s.validateFailed()
}

// run carries out what the language runtime asks for.
func (s *Stream) run(effects []oui.Effect) {
	for len(effects) > 0 {
		effect := effects[0]
		effects = effects[1:]
		switch effect := effect.(type) {
		case oui.FetchEffect:
			// There are no tools, so each call is answered with that. A query
			// keeps its defaults, an action stops, and both give a problem.
			var result oui.Value
			err := oui.ErrToolNotFound
			if s.handler != nil && s.handler.callTool != nil {
				result, err = s.handler.callTool(effect)
			}
			effects = append(effects, s.runtime.Deliver(effect.ID, result, err, time.Now())...)
		case oui.EventEffect:
			s.events = append(s.events, effect.Event)
		}
	}
	s.stale = true
}

// Text returns the program as far as it has arrived, to be stored and rendered
// again with [Library.Render].
func (s *Stream) Text() string { return s.text.String() }

// Frame renders the program as far as it has arrived and reports whether the
// result differs from that of the last call. The frame is nil as long as there
// is nothing to show, and stays nil when the answer is no program at all, for
// instance because the model answered in prose.
//
// A frame is finished markup: it holds everything ctx had to give, and can be
// rendered any number of times. It is the whole interface, so it replaces the
// frame before it.
func (s *Stream) Frame(ctx context.Context) (frame mx.Component, changed bool) {
	if !s.stale {
		return s.frame, false
	}
	s.stale = false
	if !s.ended {
		s.runtime.SetProgram(s.program, true)
	}
	tree, _ := s.runtime.Tree()
	r := &renderer{
		ctx:         ctx,
		lib:         s.lib,
		streaming:   !s.ended,
		lastGood:    s.lastGood,
		good:        make(map[string]string),
		reported:    s.reported,
		interactive: s.ended && s.handler != nil,
		answerID:    s.answerID,
		runtime:     s.runtime,
		mutations:   make(map[string]bool),
		places:      make(map[place]int),
		fixed:       make(map[place]int),
		ids:         make(map[string]int),
		known:       make(map[Problem]bool),
	}
	if s.ended && s.lib.interactive {
		program := s.Text()
		r.repeats = strings.Contains(program, "@Each")
		r.salt = shortHash(s.answerID, program)
		if s.program.Root != nil {
			countPlaces(s.program.Root, r.fixed)
		}
		for _, name := range s.program.Mutations() {
			r.mutations[name] = true
		}
		if tree != nil {
			countPlaces(tree, r.places)
		}
	}
	var markup string
	if tree != nil {
		markup, _ = r.element(tree)
	}
	if markup == "" && !s.ended {
		// Nothing to show yet, or for a moment no longer, as when a code
		// fence makes the parser start over.
		return s.frame, false
	}
	s.lastGood = r.good
	if r.tooLarge {
		r.report(frameTooLarge)
	}
	s.rendered = r.problems
	s.actions, s.fields = r.actions, r.fields
	if markup == s.markup {
		return s.frame, false
	}
	s.markup = markup
	s.frame = nil
	if markup != "" {
		s.frame = mx.Raw(markup)
		if s.handler != nil {
			s.frame = s.handler.root(ctx, s.answerID, s.frame, rootState{})
		}
	}
	return s.frame, true
}

// Problems returns what the model got wrong, each once and at most 100, or nil
// as long as the program is not complete, when what looks like a mistake may
// only be unfinished. Problems of rendering are those of the last
// [Stream.Frame], so call it before.
func (s *Stream) Problems() []Problem {
	if !s.ended {
		return nil
	}
	var problems []Problem
	if s.cutOff {
		problems = append(problems, programTooLarge)
	}
	if len(s.program.StatementNames()) == 0 {
		problems = append(problems, noProgram)
	}
	for _, p := range s.runtime.Problems() {
		problems = append(problems, problemFromLang(p))
	}
	if s.endsInStatement() {
		problems = append(problems, incomplete)
	}
	for _, name := range s.program.Unresolved {
		problems = append(problems, unresolvedReference(name))
	}
	problems = slices.Concat(problems, s.rendered)
	if !slices.ContainsFunc(problems, dropsStatements) {
		for _, name := range s.program.Orphans {
			problems = append(problems, unusedStatement(name))
		}
	}
	if s.frame == nil && !s.stale {
		s.lib.markFatal(problems)
	}
	return limitProblems(problems)
}

// statementLine matches a line a statement starts in, or continues in with an
// operator.
var statementLine = regexp.MustCompile(`^\s*(\$?[A-Za-z_][A-Za-z0-9_]*\s*=[^=]|[?:+.]|&&|\|\|)`)

// endsInStatement reports whether the program ends in the middle of a
// statement, and not in that of a sentence the model added below it, where an
// apostrophe opens a string.
func (s *Stream) endsInStatement() bool {
	if !s.program.Incomplete || len(s.program.StatementNames()) == 0 {
		return false
	}
	text := s.text.String()
	const maxSentenceLines = 10
	for range maxSentenceLines {
		start := strings.LastIndexByte(text, '\n') + 1
		if start == 0 || statementLine.MatchString(text[start:]) {
			return true
		}
		text = text[:start-1]
		if !oui.Parse(text, s.lib.lang).Incomplete {
			return false
		}
	}
	return true
}

// SendSSE renders the program while chunks delivers it and sends every frame
// as an event with the given name. The event's data is the markup of the whole
// interface, so the element that receives it replaces its content, which is
// what [unger.software/go-mx/hx.SSESwap] does by default.
//
// chunks is the text the model streams, as a range over the client library of
// the model provider gives it. An error it yields ends the stream and is
// returned; the frames sent so far stay on the page, and it is up to the
// caller to report the error with [mx.SSEResponse.SendError]. A nil error
// means that the last frame was sent and [Stream.Problems] is complete.
//
// Frames are at least [Stream.FrameInterval] apart. What arrives in between is
// part of the next frame, sent with the next chunk or at the end.
//
// A stream of a [Handler] calls [Handler.SaveProgram] after [Stream.End].
// If saving fails, SendSSE returns that error without sending the frame
// that enables the buttons and inputs.
func (s *Stream) SendSSE(ctx context.Context, response *mx.SSEResponse, event string, chunks iter.Seq2[string, error]) error {
	interval := s.FrameInterval
	if interval == 0 {
		interval = DefaultFrameInterval
	}
	var lastFrame time.Time
	// Parsing starts again at the beginning of the statement for every push,
	// so the chunks of one frame are pushed together.
	var arrived strings.Builder
	const maxArrived = 64 << 10
	push := func() {
		s.Push(arrived.String())
		arrived.Reset()
	}
	for chunk, err := range chunks {
		arrived.WriteString(chunk)
		if err == nil {
			// Without a changed frame there is no Send to notice it.
			err = ctx.Err()
		}
		if err != nil {
			push()
			return err
		}
		if time.Since(lastFrame) < interval {
			if arrived.Len() > maxArrived {
				push()
			}
			continue
		}
		push()
		frame, changed := s.Frame(ctx)
		lastFrame = time.Now()
		if !changed {
			continue
		}
		err = response.Send(ctx, event, frame)
		if err != nil {
			return err
		}
	}
	push()
	s.End()
	if s.handler != nil {
		err := s.handler.SaveProgram(ctx, s.answerID, s.Text())
		if err != nil {
			return err
		}
	}
	if frame, changed := s.Frame(ctx); changed {
		return response.Send(ctx, event, frame)
	}
	return ctx.Err()
}
