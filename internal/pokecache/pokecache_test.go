package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	c := NewCache(time.Minute)
	c.Add("a", []byte("apple"))
	c.Add("b", []byte("banana"))

	if data, result := c.Get("a"); string(data) != "apple" || result != true {
		t.Errorf("expected apple and true, got %s and %v", data, result)
	}

	if data, result := c.Get("b"); string(data) != "banana" || result != true {
		t.Errorf("expected banana and true, got %s and %v", data, result)
	}
}

func TestGetMissing(t *testing.T) {
	c := NewCache(time.Minute)
	data, result := c.Get("a")
	if data != nil || result != false {
		t.Errorf("expected nil and false, got %s and %v", data, result)
	}
}

func TestAddReplace(t *testing.T) {
	c := NewCache(time.Minute)
	c.Add("b", []byte("banana"))
	c.Add("b", []byte("berry"))

	if data, result := c.Get("b"); string(data) != "berry" || result != true {
		t.Errorf("expected berry and true, got %s and %v", data, result)
	}
}

func TestFreshEntries(t *testing.T) {
	c := NewCache(time.Minute)

	c.Add("a", []byte("apple"))

	time.Sleep(100 * time.Millisecond)

	if data, result := c.Get("a"); string(data) != "apple" || result != true {
		t.Errorf("expected apple and true, got %s and %v", data, result)
	}
}

func TestOldEntries(t *testing.T) {
	c := NewCache(10 * time.Millisecond)

	c.Add("a", []byte("apple"))

	time.Sleep(100 * time.Millisecond)

	if data, result := c.Get("a"); string(data) != "" || result != false {
		t.Errorf("expected '' and false, got %s and %v", data, result)
	}
}
