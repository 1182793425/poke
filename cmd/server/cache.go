package main

import (
	"bufio"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Cache is disposable acceleration, never the authority for wallets, sessions or game state.
type Cache interface {
	Get(string) ([]byte, bool)
	Set(string, []byte, time.Duration)
}
type cacheItem struct {
	data    []byte
	expires time.Time
}
type memoryCache struct {
	mu    sync.Mutex
	items map[string]cacheItem
}

func (m *memoryCache) Get(k string) ([]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.items[k]
	if !ok || time.Now().After(v.expires) {
		delete(m.items, k)
		return nil, false
	}
	return append([]byte(nil), v.data...), true
}
func (m *memoryCache) Set(k string, v []byte, ttl time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.items) >= 512 {
		m.items = map[string]cacheItem{}
	}
	m.items[k] = cacheItem{append([]byte(nil), v...), time.Now().Add(ttl)}
}

var errCacheMiss = errors.New("cache miss")

type respCache struct {
	mu                          sync.Mutex
	retryAfter                  time.Time
	address, password, username string
	db                          int
	tls                         bool
}

func readRESP(r *bufio.Reader) ([]byte, error) {
	line, e := r.ReadString('\n')
	if e != nil {
		return nil, e
	}
	if len(line) < 3 {
		return nil, fmt.Errorf("invalid RESP")
	}
	switch line[0] {
	case '+', ':':
		return []byte(strings.TrimSpace(line[1:])), nil
	case '-':
		return nil, fmt.Errorf("cache command failed")
	case '$':
		n, e := strconv.Atoi(strings.TrimSpace(line[1:]))
		if e == nil && n == -1 {
			return nil, errCacheMiss
		}
		if e != nil || n < 0 || n > 4<<20 {
			return nil, fmt.Errorf("cache miss or invalid size")
		}
		b := make([]byte, n+2)
		_, e = io.ReadFull(r, b)
		return b[:n], e
	}
	return nil, fmt.Errorf("unsupported RESP")
}
func command(c net.Conn, r *bufio.Reader, args ...string) ([]byte, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, v := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(v), v)
	}
	if _, e := io.WriteString(c, b.String()); e != nil {
		return nil, e
	}
	return readRESP(r)
}
func (c *respCache) call(args ...string) ([]byte, error) {
	dialer := &net.Dialer{Timeout: 150 * time.Millisecond}
	var conn net.Conn
	var e error
	if c.tls {
		conn, e = tls.DialWithDialer(dialer, "tcp", c.address, &tls.Config{MinVersion: tls.VersionTLS12})
	} else {
		conn, e = dialer.Dial("tcp", c.address)
	}
	if e != nil {
		return nil, e
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(200 * time.Millisecond))
	r := bufio.NewReader(conn)
	if c.password != "" {
		auth := []string{"AUTH", c.password}
		if c.username != "" {
			auth = []string{"AUTH", c.username, c.password}
		}
		if _, e = command(conn, r, auth...); e != nil {
			return nil, e
		}
	}
	if c.db != 0 {
		if _, e = command(conn, r, "SELECT", strconv.Itoa(c.db)); e != nil {
			return nil, e
		}
	}
	return command(conn, r, args...)
}
func (c *respCache) try(args ...string) ([]byte, error) {
	c.mu.Lock()
	if time.Now().Before(c.retryAfter) {
		c.mu.Unlock()
		return nil, errors.New("cache cooling down")
	}
	c.mu.Unlock()
	v, e := c.call(args...)
	if e != nil && !errors.Is(e, errCacheMiss) {
		c.mu.Lock()
		c.retryAfter = time.Now().Add(10 * time.Second)
		c.mu.Unlock()
	}
	return v, e
}
func (c *respCache) Get(k string) ([]byte, bool) { v, e := c.try("GET", k); return v, e == nil }
func (c *respCache) Set(k string, v []byte, ttl time.Duration) {
	_, _ = c.try("SET", k, string(v), "PX", strconv.FormatInt(ttl.Milliseconds(), 10))
}
func cacheFromEnvironment() Cache {
	raw := os.Getenv("POKE_CACHE_URL")
	if raw == "" {
		return &memoryCache{items: map[string]cacheItem{}}
	}
	u, e := url.Parse(raw)
	if e != nil || (u.Scheme != "redis" && u.Scheme != "rediss") || u.Host == "" {
		log.Fatal("POKE_CACHE_URL must be redis://host:port/db")
	}
	address := u.Host
	if u.Port() == "" {
		address = net.JoinHostPort(u.Hostname(), "6379")
	}
	c := &respCache{address: address, tls: u.Scheme == "rediss"}
	if u.User != nil {
		c.username = u.User.Username()
		c.password, _ = u.User.Password()
	}
	if u.Path != "" && u.Path != "/" {
		c.db, e = strconv.Atoi(strings.TrimPrefix(u.Path, "/"))
		if e != nil || c.db < 0 {
			log.Fatal("invalid cache database")
		}
	}
	if _, e = c.call("PING"); e != nil {
		log.Print("Cache unavailable; requests fall back to authoritative state")
	}
	return c
}
