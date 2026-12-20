package tw

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) *http.Response

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func mockHTTP(t *testing.T, f transportFunc) {
	old, base := http.DefaultTransport, G_BASE_URL
	t.Cleanup(func() { http.DefaultTransport, G_BASE_URL = old, base })
	http.DefaultTransport = f
}

func reply(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestIndependentSearchClients(t *testing.T) {
	const query, cursor = "Go + X & #测试", "a+b/c==&x=1"
	var calls int
	mockHTTP(t, func(r *http.Request) *http.Response {
		calls++
		q := r.URL.Query()
		if r.URL.Path != "/twitter/tweet/advanced_search" || q.Get("query") != query {
			t.Fatal(r.URL)
		}
		switch r.URL.Host {
		case "custom.example":
			if r.Header.Get("X-API-Key") != "old" {
				t.Fatal("wrong custom gateway key")
			}
		case "api.blipbird.com":
			if r.Header.Get("X-API-Key") != "new" || q.Get("queryType") != "Top" || q.Get("cursor") != cursor {
				t.Fatal("wrong provider parameters")
			}
		default:
			t.Fatal(r.URL)
		}
		return reply(200, `{"status":"success","tweets":[{"id":"7"}],"has_next_page":true,"next_cursor":"next+"}`)
	})
	legacy := NewTwUserTool("old")
	current := NewBlipbirdUserTool("new")
	G_BASE_URL = "https://custom.example/twitter/"
	page, err := current.AdvancedSearch(query, TW_QUERY_TYPE_TOP, cursor)
	if err != nil || !page.HasNextPage || page.NextCursor != "next+" || len(page.Tweets) != 1 || page.Tweets[0].ID != "7" {
		t.Fatalf("page=%v err=%v", page, err)
	}
	if _, err := legacy.AdvancedSearch("Go+%2B+X+%26+%23%E6%B5%8B%E8%AF%95", "Latest", ""); err != nil || calls != 2 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func TestUserReads(t *testing.T) {
	mockHTTP(t, func(r *http.Request) *http.Response {
		if r.URL.Scheme != "https" || r.URL.Host != "api.blipbird.com" || r.Header.Get("X-API-Key") != "new" {
			t.Fatal("wrong destination")
		}
		q := r.URL.Query()
		switch r.URL.Path {
		case "/twitter/user/info":
			if q.Get("userName") != "sample" {
				t.Fatal(r.URL)
			}
			return reply(200, `{"status":"success","data":{"id":"7"}}`)
		case "/twitter/user/batch_info_by_ids":
			if q.Get("userIds") != "7,8" {
				t.Fatal(r.URL)
			}
			return reply(200, `{"status":"success","users":[{"id":"8"}]}`)
		case "/twitter/user/last_tweets":
			if q.Get("userId") != "7" || q.Has("userName") || q.Get("cursor") != "x+y" {
				t.Fatal(r.URL)
			}
			return reply(200, `{"status":"success","data":{"tweets":[{"id":"9"}]},"has_next_page":false}`)
		case "/twitter/user/followings":
			if q.Get("cursor") != "a&b" || q.Get("userName") != "sample" {
				t.Fatal(r.URL)
			}
			return reply(200, `{"status":"success","followings":[{"screen_name":"other"}]}`)
		}
		t.Fatal(r.URL)
		return nil
	})
	client := NewBlipbirdUserTool("new")
	if p, err := client.GetUserInfoByName("sample"); err != nil || p.Data.ID != "7" {
		t.Fatal(p, err)
	}
	if p, err := client.GetUserInfoByIDs([]string{"7", "8"}); err != nil || len(p.Users) != 1 || p.Users[0].ID != "8" {
		t.Fatal(p, err)
	}
	if p, err := client.GetUserLastTweets("7", "ignored", "x+y"); err != nil || len(p.Data.Tweets) != 1 || p.Data.Tweets[0].ID != "9" {
		t.Fatal(p, err)
	}
	if p, err := client.GetUserFollwings("sample", "a&b"); err != nil || len(p.Followings) != 1 || p.Followings[0].ScreenName != "other" {
		t.Fatal(p, err)
	}
}

func TestRejectBeforeSending(t *testing.T) {
	mockHTTP(t, func(*http.Request) *http.Response { t.Fatal("unexpected request"); return nil })
	client := NewBlipbirdUserTool("new")
	if _, err := NewBlipbirdUserTool(" ").GetUserInfoByName("sample"); err == nil {
		t.Fatal("blank key")
	}
	if _, err := client.AdvancedSearch("q", "Media", ""); err == nil {
		t.Fatal("unsupported search type")
	}
	for _, ids := range [][]string{{"1,2"}, {"1&x=2"}, make([]string, 101)} {
		if _, err := client.GetUserInfoByIDs(ids); err == nil {
			t.Fatal("invalid batch")
		}
	}
}

func TestGone(t *testing.T) {
	mockHTTP(t, func(r *http.Request) *http.Response {
		if r.URL.Host != "api.twitterapi.io" || r.Header.Get("X-API-Key") != "old" {
			t.Fatal("wrong destination")
		}
		return reply(410, `{"status":"error","code":"service_discontinued"}`)
	})
	if _, err := NewTwUserTool("old").AdvancedSearch("q", "Latest", ""); err == nil || !strings.Contains(err.Error(), "410") {
		t.Fatal("expected 410", err)
	}
}

func TestReadFailures(t *testing.T) {
	calls := 0
	var code int
	var body string
	mockHTTP(t, func(r *http.Request) *http.Response {
		calls++
		if r.URL.Host == "elsewhere.example" {
			t.Fatal("followed redirect")
		}
		res := reply(code, body)
		res.Header.Set("Location", "https://elsewhere.example/")
		return res
	})
	client := NewBlipbirdUserTool("new")
	for _, v := range []struct {
		code int
		body string
	}{{302, ""}, {402, ""}, {429, ""}, {200, `{"status":"error","msg":"not found"}`}, {200, "{}"}, {200, "not json"}} {
		code, body = v.code, v.body
		if _, err := client.AdvancedSearch("q", "Latest", ""); err == nil {
			t.Fatalf("accepted %d %s", code, body)
		}
	}
	if calls != 6 {
		t.Fatalf("%d requests", calls)
	}
}
