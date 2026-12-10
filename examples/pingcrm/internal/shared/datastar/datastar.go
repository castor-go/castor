package datastar

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/castor-go/castor"
)

const (
	PatchSignals  = "datastar-patch-signals"
	PatchElements = "datastar-patch-elements"
)

type View interface {
	Render(ctx context.Context, w io.Writer) error
}

type ElementOpts struct {
	Mode     string
	Selector string
}

type Component struct {
	html string
}

func (c Component) Render(ctx context.Context, w io.Writer) error {
	_, err := w.Write([]byte(c.html))
	return err
}

func NewComponent(html string) View {
	return Component{html: html}
}

func PatchElement(sse *castor.SSEWriter, view View, opts ...ElementOpts) error {
	isRegularEvent := true
	if len(opts) > 0 {
		opt := opts[0]
		if opt.Selector != "" {
			sse.Event(castor.NewEvent("selector "+opt.Selector, castor.WithName(PatchElements)))
		} else if opt.Selector == "" && opt.Mode != "" {
			sse.Event(castor.NewEvent("mode "+opt.Mode, castor.WithName(PatchElements)))
		}
		if opt.Selector != "" && opt.Mode != "" {
			sse.Event(castor.NewEvent("mode " + opt.Mode))
		}
		isRegularEvent = false
	}

	var out strings.Builder
	if err := view.Render(context.Background(), &out); err != nil {
		return err
	}
	if isRegularEvent {
		sse.Event(castor.NewEvent("elements "+out.String(), castor.WithName(PatchElements)))
	} else {
		sse.Event(castor.NewEvent("elements " + out.String()))
	}
	return nil
}

func PathSignals[T any](sse *castor.SSEWriter, data T) error {
	content, err := json.Marshal(data)
	if err != nil {
		return err
	}
	sse.Event(castor.NewEvent("signals "+string(content), castor.WithName(PatchSignals)))
	return nil
}

func Redirect(sse *castor.SSEWriter, location string) {
	src := fmt.Sprintf("<script>window.location.href='%s';</script>", location)
	if err := sse.Event(castor.NewEvent("elements "+src, castor.WithName(PatchElements))); err != nil {
		log.Print(err)
	}
	sse.Close()
}

func RemoveElement(sse *castor.SSEWriter, selector string) {
	sse.Event(castor.NewEvent("selector "+selector, castor.WithName(PatchElements)))
	sse.Event(castor.NewEvent("mode remove"))
}

func ReadSignals(req *http.Request, data any) error {
	if req.Method == "GET" {
		params := castor.GetQueryParam(req, "datastar")
		log.Default().Println(params)
	}
	if err := castor.ReadJson(req, data); err != nil {
		return err
	}
	return nil
}
