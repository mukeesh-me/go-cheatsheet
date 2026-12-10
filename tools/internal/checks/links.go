package checks

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"gocheatsheet/tools/internal/site"
)

// ---------------------------------------------------------------------------
// checklinks (online)
// ---------------------------------------------------------------------------

var externalLinkRe = regexp.MustCompile(`\]\((https://[^)\s]+)\)|href="(https://[^"]+)"`)

// ExternalLinks returns every external link of the pages (DocLink hrefs, Markdown links, and
// href attributes), with the places that use it.
func ExternalLinks(pages []*site.Page) map[string][]string {
	links := map[string][]string{}
	for _, p := range pages {
		inFence := false
		for i, l := range p.Lines {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				inFence = !inFence
			}
			if inFence {
				continue
			}
			for _, m := range externalLinkRe.FindAllStringSubmatch(l, -1) {
				u := m[1] + m[2]
				links[u] = append(links[u], fmt.Sprintf("%s:%d", p.Path, i+1))
			}
		}
	}
	return links
}

// Links fetches every external link of the site and checks that the page answers 200 and
// that the page has the id of the link's #fragment. It needs the network, so CI runs it on a
// schedule (links.yml), not on each pull request.
func Links(root string, paths []string, concurrency int) (*site.Result, error) {
	r := &site.Result{Name: "checklinks"}
	pages, err := site.LoadPages(root)
	if err != nil {
		return nil, err
	}
	links := ExternalLinks(site.Selected(pages, paths))
	byPage := map[string][]string{} // page URL without fragment -> links
	for u := range links {
		pu, err := url.Parse(u)
		if err != nil {
			r.Errorf("%s: %v (%s)", u, err, links[u][0])
			continue
		}
		pu.Fragment = ""
		byPage[pu.String()] = append(byPage[pu.String()], u)
	}
	targets := site.SortedKeys(byPage)
	type fetched struct {
		ids map[string]bool
		err error
	}
	results := make([]fetched, len(targets))
	client := &http.Client{Timeout: 60 * time.Second}
	sem := make(chan struct{}, max(1, concurrency))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i].ids, results[i].err = fetchIDs(client, t)
		})
	}
	wg.Wait()
	for i, t := range targets {
		us := byPage[t]
		sort.Strings(us)
		for _, u := range us {
			r.Total++
			where := strings.Join(links[u], ", ")
			if len(links[u]) > 3 {
				where = strings.Join(links[u][:3], ", ") + fmt.Sprintf(" and %d more", len(links[u])-3)
			}
			frag := ""
			if pu, err := url.Parse(u); err == nil {
				frag = pu.Fragment
			}
			switch {
			case results[i].err != nil:
				r.Errorf("%s: %v (%s)", u, results[i].err, where)
			case frag != "" && !results[i].ids[frag]:
				r.Errorf("%s: the page has no id %q (%s)", u, frag, where)
			default:
				r.Covered++
			}
		}
	}
	return r, nil
}

var idAttrRe = regexp.MustCompile(`\s(?:id|name)="([^"]+)"`)

// fetchIDs gets a page and returns the id and name attributes of its HTML. It retries after
// rate limits and server errors.
func fetchIDs(client *http.Client, u string) (map[string]bool, error) {
	var lastErr error
	for attempt := range 4 {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt*attempt) * 5 * time.Second)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			cancel()
			return nil, err
		}
		req.Header.Set("User-Agent", "go-core-reference-linkcheck")
		resp, err := client.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()
		switch {
		case err != nil:
			lastErr = err
			continue
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			continue
		case resp.StatusCode != http.StatusOK:
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		ids := map[string]bool{}
		for _, m := range idAttrRe.FindAllStringSubmatch(string(body), -1) {
			ids[m[1]] = true
		}
		return ids, nil
	}
	return nil, lastErr
}
