package support

import (
	"math"
	"strconv"

	"github.com/goravel/framework/contracts/database/orm"
	contractshttp "github.com/goravel/framework/contracts/http"
)

// pagesEachSide is how many page links Laravel shows around the current one.
const pagesEachSide = 3

type PageLink struct {
	URL    *string `json:"url"`
	Label  string  `json:"label"`
	Page   *int    `json:"page"`
	Active bool    `json:"active"`
}

type gap struct {
	URL    *string `json:"url"`
	Label  string  `json:"label"`
	Active bool    `json:"active"`
}

// Page is the JSON of Laravel's LengthAwarePaginator.
type Page[T any] struct {
	CurrentPage  int     `json:"current_page"`
	Data         []T     `json:"data"`
	FirstPageURL string  `json:"first_page_url"`
	From         *int    `json:"from"`
	LastPage     int     `json:"last_page"`
	LastPageURL  string  `json:"last_page_url"`
	Links        []any   `json:"links"`
	NextPageURL  *string `json:"next_page_url"`
	Path         string  `json:"path"`
	PerPage      int     `json:"per_page"`
	PrevPageURL  *string `json:"prev_page_url"`
	To           *int    `json:"to"`
	Total        int64   `json:"total"`
}

// Paginate reads ?page= and loads that page of the query into rows.
func Paginate(ctx contractshttp.Context, query orm.Query, perPage int, rows any) (current int, total int64, err error) {
	current, err = strconv.Atoi(ctx.Request().Query("page"))
	if err != nil || current < 1 || current > math.MaxInt32 {
		current = 1
	}

	err = query.Paginate(current, perPage, rows, &total)

	return current, total, err
}

func NewPage[T any](ctx contractshttp.Context, data []T, current, perPage int, total int64) Page[T] {
	path := AppURL() + ctx.Request().Origin().URL.EscapedPath()
	last := max(1, int((total+int64(perPage)-1)/int64(perPage)))
	link := func(number int) *string {
		url := path + "?page=" + strconv.Itoa(max(1, number))
		return &url
	}

	page := Page[T]{
		CurrentPage: current, Data: List(data), FirstPageURL: *link(1), LastPage: last, LastPageURL: *link(last),
		Path: path, PerPage: perPage, Total: total,
	}
	if len(data) > 0 {
		from := (current-1)*perPage + 1
		to := from + len(data) - 1
		page.From, page.To = &from, &to
	}

	previous, next := PageLink{Label: "&laquo; Previous"}, PageLink{Label: "Next &raquo;"}
	if current > 1 {
		number := current - 1
		previous.URL, previous.Page = link(number), &number
	}
	if current < last {
		number := current + 1
		next.URL, next.Page = link(number), &number
	}
	page.PrevPageURL, page.NextPageURL = previous.URL, next.URL

	page.Links = append(page.Links, previous)
	for i, window := range pageWindows(current, last) {
		if i > 0 {
			page.Links = append(page.Links, gap{Label: "..."})
		}
		for number := window[0]; number <= window[1]; number++ {
			page.Links = append(page.Links, PageLink{
				URL: link(number), Label: strconv.Itoa(number), Page: &number, Active: number == current,
			})
		}
	}
	page.Links = append(page.Links, next)

	return page
}

// pageWindows returns the ranges of page numbers to show, as Laravel's UrlWindow.
func pageWindows(current, last int) [][2]int {
	const window = pagesEachSide + 4

	switch {
	case last < pagesEachSide*2+8:
		return [][2]int{{1, last}}
	case current <= window:
		return [][2]int{{1, window + pagesEachSide}, {last - 1, last}}
	case current > last-window:
		return [][2]int{{1, 2}, {last - (window + pagesEachSide - 1), last}}
	default:
		return [][2]int{{1, 2}, {current - pagesEachSide, current + pagesEachSide}, {last - 1, last}}
	}
}
