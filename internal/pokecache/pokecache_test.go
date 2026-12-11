package pokecache

import (
	"testing"
	"time"
)

func TestAdd(t *testing.T) {
	cases := []struct {
		key string
		val []byte
	}{
		{key: "https://example.com/books/1", val: []byte(`{"title":"Dune"}`)},
		{key: "https://example.com/books/2", val: []byte(`{"title":"Emma"}`)},
	}

	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			cache := NewCache(5 * time.Millisecond)
			cache.Add(c.key, c.val)

			got, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected %s, but was missing", c.key)
				return
			}
			if string(got) != string(c.val) {
				t.Errorf("expected %s, got %s", c.val, got)
			}
		})

	}

}

func TestGetMissing(t *testing.T) {
	cache := NewCache(5 * time.Millisecond)

	got, ok := cache.Get("not added")
	if ok {
		t.Errorf("expected exist check to be false, got %v", ok)
	}
	if got != nil {
		t.Errorf("expected nil, got %v", got)
	}

}

func TestAddReplaces(t *testing.T) {
	cache := NewCache(5 * time.Millisecond)
	cache.Add("https://example.com/books/1", []byte(`{"title":"Dune"}`))
	cache.Add("https://example.com/books/1", []byte(`{"title":"Emma"}`))

	got, ok := cache.Get("https://example.com/books/1")
	if !ok {
		t.Errorf("expected exist to be true, got %v", ok)
	}

	if string(got) != (`{"title":"Emma"}`) {
		t.Errorf("expected replaced value, got %v", got)
	}
}

func TestMultipleKeys(t *testing.T) {
	cache := NewCache(5 * time.Millisecond)
	cases := []struct {
		key string
		val []byte
	}{
		{key: "https://example.com/books/1", val: []byte(`{"title":"Dune"}`)},
		{key: "https://example.com/books/2", val: []byte(`{"title":"Emma"}`)},
		{key: "https://example.com/books/3", val: []byte(`{"title":"Titanic"}`)},
		{key: "https://example.com/books/4", val: []byte(`{"title":"Das Kapital"}`)},
		{key: "https://example.com/books/5", val: []byte(`{"title":"Of Mice and Men"}`)},
	}

	for _, c := range cases {
		cache.Add(c.key, c.val)
	}

	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {

			got, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find %s, but was missing", c.key)
				return
			}
			if string(got) != string(c.val) {
				t.Errorf("expected %s, got %s", c.val, got)
			}
		})
	}
}

func TestReaping(t *testing.T) {
	cache := NewCache(5 * time.Millisecond)
	cache.Add("https://example.com/books/1", []byte(`{"title":"Dune"}`))

	got, ok := cache.Get("https://example.com/books/1")
	if !ok {
		t.Errorf("expected exist to be true, got %v", ok)
	}
	if string(got) != string(`{"title":"Dune"}`) {
		t.Errorf("expected Dune, got %v", got)
	}

	time.Sleep(15 * time.Millisecond)

	got, ok = cache.Get("https://example.com/books/1")
	if ok {
		t.Errorf("expected exist check to be false, got %v", ok)
	}
	if got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}
