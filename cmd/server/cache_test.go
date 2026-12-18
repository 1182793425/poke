package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMemoryCacheExpiresAndCopies(t *testing.T) {
	c := &memoryCache{items: map[string]cacheItem{}}
	v := []byte("data")
	c.Set("key", v, time.Hour)
	v[0] = 'x'
	got, ok := c.Get("key")
	if !ok || string(got) != "data" {
		t.Fatal("cache aliases input")
	}
	got[0] = 'x'
	got, _ = c.Get("key")
	if string(got) != "data" {
		t.Fatal("cache aliases output")
	}
	c.Set("old", v, -time.Second)
	if _, ok := c.Get("old"); ok {
		t.Fatal("expired entry")
	}
}
func TestRESPReplies(t *testing.T) {
	v, e := readRESP(bufio.NewReader(strings.NewReader("$5\r\nhello\r\n")))
	if e != nil || string(v) != "hello" {
		t.Fatal(v, e)
	}
	for _, reply := range []string{"$-1\r\n", "$99999999\r\n", "-ERR invalid\r\n"} {
		if _, e := readRESP(bufio.NewReader(strings.NewReader(reply))); e == nil {
			t.Fatal("invalid response accepted")
		}
	}
}

func TestRESPCacheWireRoundTrip(t *testing.T) {
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer listener.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		var saved string
		for i := 0; i < 2; i++ {
			conn, e := listener.Accept()
			if e != nil {
				return
			}
			reader := bufio.NewReader(conn)
			line, e := reader.ReadString('\n')
			if e != nil {
				conn.Close()
				return
			}
			n, _ := strconv.Atoi(strings.TrimSpace(line[1:]))
			args := make([]string, n)
			for j := range args {
				v, e := readRESP(reader)
				if e != nil {
					conn.Close()
					return
				}
				args[j] = string(v)
			}
			if args[0] == "SET" && len(args) == 5 && args[3] == "PX" {
				saved = args[2]
				fmt.Fprint(conn, "+OK\r\n")
			} else if args[0] == "GET" {
				fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(saved), saved)
			}
			conn.Close()
		}
	}()
	c := &respCache{address: listener.Addr().String()}
	c.Set("key", []byte("hello\r\n世界"), time.Minute)
	v, ok := c.Get("key")
	if !ok || string(v) != "hello\r\n世界" {
		t.Fatalf("wire round trip failed: %q", v)
	}
	<-done
}

func TestExternalCacheIntegration(t *testing.T) {
	endpoint := os.Getenv("POKE_TEST_CACHE_URL")
	if endpoint == "" {
		t.Skip("set POKE_TEST_CACHE_URL for Garnet/Redis integration")
	}
	t.Setenv("POKE_CACHE_URL", endpoint)
	c := cacheFromEnvironment()
	remote, ok := c.(*respCache)
	if !ok {
		t.Fatal("external cache was not selected")
	}
	if _, e := remote.call("PING"); e != nil {
		t.Fatal(e)
	}
	key := "poke:test:" + uid()
	c.Set(key, []byte("Garnet 联调"), 100*time.Millisecond)
	if v, ok := c.Get(key); !ok || string(v) != "Garnet 联调" {
		t.Fatal("real cache SET/GET failed")
	}
	time.Sleep(180 * time.Millisecond)
	if _, ok := c.Get(key); ok {
		t.Fatal("real cache TTL did not expire")
	}
	s := &server{cache: c}
	a := registerClient(t, s, "cache_integration")
	a.create(`{}`)
	request := func() []byte {
		t.Helper()
		r := httptest.NewRequest("GET", "/api/rooms", nil)
		r.Header.Set("Authorization", "Bearer "+a.auth)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		return append([]byte(nil), w.Body.Bytes()...)
	}
	first := request()
	cacheKey := fmt.Sprintf("poke:%s:lobby:%d:", s.cacheNamespace, s.directoryVersion)
	cached, ok := c.Get(cacheKey)
	if !ok || string(cached) != string(first) {
		t.Fatal("directory was not stored in Garnet")
	}
	if string(request()) != string(first) {
		t.Fatal("cached directory differs")
	}
	a.create(`{}`)
	if string(request()) == string(first) {
		t.Fatal("directory cache failed to invalidate after room creation")
	}
}
