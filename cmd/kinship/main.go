//go:build js && wasm

// kinship is the front page's Go, compiled to wasm: the search over the
// name shards (internal/index) and the kinship overlay, the chain of
// ties (internal/kin) from a chosen person to the featured life. The
// matcher is the service's (names), so a name is found the same way in
// both. The page gives it #q, #results and the <dialog id="kinship">,
// and names the featured life in data-featured on <main>.
package main

import (
	"encoding/json"
	"fmt"
	"errors"
	"html"
	"strings"
	"syscall/js"

	"git.bytestone.uk/hum3/life-weaver/internal/index"
	"git.bytestone.uk/hum3/life-weaver/internal/kin"
	"git.bytestone.uk/hum3/life-weaver/pid"
)

// maxResults is how many matches the list shows.
const maxResults = 20

var (
	doc      = js.Global().Get("document")
	results  = doc.Call("getElementById", "results")
	dialog   = doc.Call("getElementById", "kinship")
	featured pid.ID
	shards   = map[string][]index.Entry{} // fetched shards, by key
	ties     kin.Ties                     // fetched once, on the first overlay
	latest   int                          // the last query typed; an older answer is dropped
)

func main() {
	main := doc.Call("querySelector", "main[data-featured]")
	if !main.IsNull() {
		featured, _ = pid.Parse(main.Get("dataset").Get("featured").String())
	}
	q := doc.Call("getElementById", "q")
	q.Call("addEventListener", "input", js.FuncOf(func(this js.Value, args []js.Value) any {
		latest++
		go search(latest, q.Get("value").String())
		return nil
	}))
	results.Call("addEventListener", "click", js.FuncOf(func(this js.Value, args []js.Value) any {
		button := args[0].Get("target").Call("closest", "button[data-id]")
		if button.IsNull() {
			return nil
		}
		id, err := pid.Parse(button.Get("dataset").Get("id").String())
		if err == nil {
			go overlay(id)
		}
		return nil
	}))
	<-make(chan struct{})
}

// search lists the entries the query finds in the shard its longest word names.
func search(seq int, q string) {
	key := index.Shard(q)
	if key == "" {
		results.Set("innerHTML", "")
		return
	}
	shard, ok := shards[key]
	if !ok {
		var err error
		if shard, err = fetchShard(key); err != nil {
			results.Set("innerHTML", `<li class="none">`+html.EscapeString(err.Error())+`</li>`)
			return
		}
		shards[key] = shard
	}
	if seq != latest {
		return
	}
	found := index.Find(shard, q)
	if len(found) == 0 {
		results.Set("innerHTML", `<li class="none">No one of that name.</li>`)
		return
	}
	var b strings.Builder
	for i, e := range found {
		if i == maxResults {
			fmt.Fprintf(&b, `<li class="none">and %d more</li>`, len(found)-maxResults)
			break
		}
		fmt.Fprintf(&b, `<li><button type="button" data-id="%s">%s</button>`, e.ID, html.EscapeString(e.Name))
		if e.Years != "" {
			fmt.Fprintf(&b, ` <span class="years">%s</span>`, html.EscapeString(e.Years))
		}
		if e.Summary != "" {
			fmt.Fprintf(&b, `<p class="summary">%s</p>`, html.EscapeString(e.Summary))
		}
		b.WriteString("</li>")
	}
	results.Set("innerHTML", b.String())
}

// fetchShard reads one shard; a shard no name starts with is not there,
// and finds no one.
func fetchShard(key string) ([]index.Entry, error) {
	var shard []index.Entry
	err := fetch(index.Dir+"/"+key+".json", &shard)
	if errors.Is(err, errNotFound) {
		return nil, nil
	}
	return shard, err
}

// overlay shows how the chosen person is connected to the featured life.
func overlay(chosen pid.ID) {
	if ties == nil {
		if err := fetch(kin.File, &ties); err != nil {
			dialog.Set("innerHTML", `<p>`+html.EscapeString(err.Error())+`</p>`+closeForm)
			dialog.Call("showModal")
			return
		}
	}
	dialog.Set("innerHTML", chainHTML(ties, chosen, featured)+closeForm)
	dialog.Call("showModal")
}

const closeForm = `<form method="dialog"><button>Close</button></form>`

// chainHTML is the chain as the overlay shows it: the chosen person, then
// each tie to the next, down to the featured life, every name a link.
func chainHTML(ties kin.Ties, chosen, featured pid.ID) string {
	from, to := ties[chosen], ties[featured]
	chain, ok := kin.Chain(ties, chosen, featured)
	switch {
	case chosen == featured:
		return fmt.Sprintf(`<h2>%s</h2><p>The featured life.</p>`, link(chosen, from))
	case !ok:
		return fmt.Sprintf(`<h2>%s</h2><p>No recorded tie to %s.</p>`, link(chosen, from), link(featured, to))
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<h2>%s to %s</h2><ol>`, html.EscapeString(from.Name), html.EscapeString(to.Name))
	for _, step := range chain {
		b.WriteString("<li>")
		if step.Tie != "" {
			fmt.Fprintf(&b, `<span class="tie">%s</span>`, step.Tie)
		}
		b.WriteString(link(step.ID, ties[step.ID]) + "</li>")
	}
	b.WriteString("</ol>")
	return b.String()
}

func link(id pid.ID, p kin.Person) string {
	s := fmt.Sprintf(`<a href="%s/">%s</a>`, id, html.EscapeString(p.Name))
	if p.Years != "" {
		s += fmt.Sprintf(` <span class="years">%s</span>`, html.EscapeString(p.Years))
	}
	return s
}

var errNotFound = errors.New("not found")

// fetch reads JSON from a path beside the page with the browser's fetch
// (net/http would do, at several times the binary's size). errNotFound
// for a 404.
func fetch(path string, v any) error {
	resp, err := await(js.Global().Call("fetch", path))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	switch status := resp.Get("status").Int(); {
	case status == 404:
		return fmt.Errorf("%s: %w", path, errNotFound)
	case status != 200:
		return fmt.Errorf("%s: %d %s", path, status, resp.Get("statusText").String())
	}
	text, err := await(resp.Call("text"))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return json.Unmarshal([]byte(text.String()), v)
}

// await blocks the calling goroutine (never the event loop's) until a
// promise settles.
func await(promise js.Value) (js.Value, error) {
	done := make(chan struct{})
	var result js.Value
	var err error
	then := js.FuncOf(func(this js.Value, args []js.Value) any {
		result = args[0]
		close(done)
		return nil
	})
	catch := js.FuncOf(func(this js.Value, args []js.Value) any {
		err = errors.New(args[0].Call("toString").String())
		close(done)
		return nil
	})
	defer then.Release()
	defer catch.Release()
	promise.Call("then", then).Call("catch", catch)
	<-done
	return result, err
}
