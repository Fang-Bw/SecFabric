package protocol

import (
	"net/url"
	"strconv"
)

type Page struct {
	Start, End, Total int
	Next              string
}

func integer(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}

// Paginate bounds both the page and its size before multiplying, avoiding
// integer overflow even when an untrusted caller supplies a huge page number.
func Paginate(total int, q url.Values, style string) Page {
	total = max(total, 0)
	limit := min(max(integer(q.Get("limit"), 500), 1), 1000)
	start := 0
	switch style {
	case "page/size":
		limit = min(max(integer(q.Get("size"), 500), 1), 1000)
		page := max(integer(q.Get("page"), 1), 1) - 1
		if page > total/limit {
			start = total
		} else {
			start = page * limit
		}
	case "offset/limit":
		start = integer(q.Get("offset"), 0)
	case "cursor":
		start = integer(q.Get("cursor"), 0)
	case "search_after":
		start = integer(q.Get("search_after"), 0)
	}
	start = min(max(start, 0), total)
	end := start + min(limit, total-start)
	next := ""
	if end < total {
		next = strconv.Itoa(end)
	}
	return Page{Start: start, End: end, Total: total, Next: next}
}
