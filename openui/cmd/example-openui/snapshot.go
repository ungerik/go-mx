package main

import (
	"context"
	"net/http"
	"net/url"

	"unger.software/go-mx"
	"unger.software/go-mx/internal/snapshot"
	"unger.software/go-mx/openui"
)

// snapshotFile is the page of a recording in the static snapshot.
func snapshotFile(rec recording) string {
	if rec.name == recordings[0].name {
		return "index.html"
	}
	return rec.name + ".html"
}

// writeSnapshot writes one static page per recording for the documentation
// site: the page the handler serves, showing the state its stream ends in.
//
// A static host cannot stream, so the snapshot drops the sse-connect
// attribute and puts the content of the last events where the stream would
// have put it. Without a server behind them, buttons and inputs are disabled.
func writeSnapshot(snap *snapshot.Options, handler http.Handler) error {
	for _, rec := range recordings {
		page, err := snapshot.Get(handler, pageURL(rec))
		if err != nil {
			return err
		}
		page, err = snapshot.Edit(page, ` sse-connect="/stream?answer=`+url.QueryEscape(rec.name)+`"`, "", 1)
		if err != nil {
			return err
		}
		for _, linked := range recordings {
			page, err = snapshot.Edit(page, `href="`+pageURL(linked)+`"`, `href="`+snapshotFile(linked)+`"`, 1)
			if err != nil {
				return err
			}
		}
		ui, problems := openui.Interactive().Render(context.Background(), rec.answer)
		for event, content := range map[string]mx.Component{
			eventProgram:  mx.Text(rec.answer),
			eventUI:       ui,
			eventProblems: problemList(problems),
		} {
			if content == nil {
				continue
			}
			markup, err := snapshot.Render(content)
			if err != nil {
				return err
			}
			page, err = snapshot.InsertAfterStartTags(page, `sse-swap="`+event+`"`, markup, 1)
			if err != nil {
				return err
			}
		}
		err = snap.Write(snapshotFile(rec), page)
		if err != nil {
			return err
		}
	}
	return nil
}
