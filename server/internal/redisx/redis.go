// Package redisx adalah client Redis RESP2 minimal (stdlib saja): cukup untuk rate limit,
// sesi, dan kode OTP. Di produksi bisa diganti go-redis tanpa mengubah pemanggil.
package redisx

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var Nil = errors.New("redis: nil")

type Client struct {
	addr, password string
	db             int
	mu             sync.Mutex
	conn           net.Conn
	rd             *bufio.Reader
}

// New menerima redis://[:password@]host:port[/db]
func New(rawURL string) (*Client, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	c := &Client{addr: u.Host}
	if p, ok := u.User.Password(); ok {
		c.password = p
	}
	if s := strings.TrimPrefix(u.Path, "/"); s != "" {
		c.db, _ = strconv.Atoi(s)
	}
	return c, c.Ping()
}

func (c *Client) connect() error {
	conn, err := net.DialTimeout("tcp", c.addr, 3*time.Second)
	if err != nil {
		return err
	}
	c.conn, c.rd = conn, bufio.NewReader(conn)
	if c.password != "" {
		if _, err := c.doLocked("AUTH", c.password); err != nil {
			return err
		}
	}
	if c.db != 0 {
		if _, err := c.doLocked("SELECT", strconv.Itoa(c.db)); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) Do(args ...string) (any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		if err := c.connect(); err != nil {
			return nil, err
		}
	}
	v, err := c.doLocked(args...)
	var ne net.Error
	if err != nil && (errors.As(err, &ne) || strings.Contains(err.Error(), "EOF") || strings.Contains(err.Error(), "broken pipe")) {
		c.conn.Close()
		c.conn = nil
		if err2 := c.connect(); err2 != nil {
			return nil, err2
		}
		v, err = c.doLocked(args...)
	}
	return v, err
}

func (c *Client) doLocked(args ...string) (any, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	_ = c.conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.conn.Write([]byte(b.String())); err != nil {
		return nil, err
	}
	return c.read()
}

func (c *Client) read() (any, error) {
	line, err := c.rd.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSuffix(line, "\r\n")
	if line == "" {
		return nil, errors.New("redis: respons kosong")
	}
	switch line[0] {
	case '+':
		return line[1:], nil
	case '-':
		return nil, errors.New("redis: " + line[1:])
	case ':':
		return strconv.ParseInt(line[1:], 10, 64)
	case '$':
		n, _ := strconv.Atoi(line[1:])
		if n < 0 {
			return nil, Nil
		}
		buf := make([]byte, n+2)
		if _, err := ioReadFull(c.rd, buf); err != nil {
			return nil, err
		}
		return string(buf[:n]), nil
	case '*':
		n, _ := strconv.Atoi(line[1:])
		out := make([]any, 0, max(n, 0))
		for i := 0; i < n; i++ {
			v, err := c.read()
			if err != nil && err != Nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	return nil, fmt.Errorf("redis: tipe tidak dikenal %q", line)
}

func ioReadFull(r *bufio.Reader, buf []byte) (int, error) {
	n := 0
	for n < len(buf) {
		m, err := r.Read(buf[n:])
		n += m
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

func (c *Client) Ping() error { _, err := c.Do("PING"); return err }

func (c *Client) Incr(key string) (int64, error) {
	v, err := c.Do("INCR", key)
	if err != nil {
		return 0, err
	}
	return v.(int64), nil
}

func (c *Client) Expire(key string, ttl time.Duration) error {
	_, err := c.Do("PEXPIRE", key, strconv.FormatInt(ttl.Milliseconds(), 10))
	return err
}

func (c *Client) PTTL(key string) (time.Duration, error) {
	v, err := c.Do("PTTL", key)
	if err != nil {
		return 0, err
	}
	return time.Duration(v.(int64)) * time.Millisecond, nil
}

func (c *Client) Set(key, val string, ttl time.Duration) error {
	_, err := c.Do("SET", key, val, "PX", strconv.FormatInt(ttl.Milliseconds(), 10))
	return err
}

func (c *Client) Get(key string) (string, error) {
	v, err := c.Do("GET", key)
	if err != nil {
		return "", err
	}
	return v.(string), nil
}

func (c *Client) Del(key string) error { _, err := c.Do("DEL", key); return err }
