/* Copyright 2023 Huawei Technologies Co., Ltd.

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

// Package limiter implement a token bucket limiter
package limiter

import (
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"

	"ascend-common/common-utils/cache"
)

const (
	len2          = 2
	testCacheSize = 16
	mockIP        = "127.0.0.1"
	mockIPKey     = "key-conn-127.0.0.1"
	mockPort      = 1234
)

func TestLimitListenerAccept(t *testing.T) {
	convey.Convey("test Accept function", t, func() {

		limitLor, err := LimitListener(&mockLicener{}, len2, len2, DefaultCacheSize)
		if err != nil {
			return
		}
		l, ok := limitLor.(*localLimitListener)
		if !ok {
			return
		}
		mock2 := gomonkey.ApplyFunc(getIpAndKey, func(net.Conn) (string, string) {
			return "127.0.0.1", "key-127.0.0.1"
		})
		defer mock2.Reset()
		convey.Convey("acquire token success", func() {
			_, err = l.Accept()
			convey.So(err, convey.ShouldEqual, nil)
		})

		convey.Convey("accept failed", func() {
			mock := gomonkey.ApplyMethodFunc(l.Listener, "Accept", func() (net.Conn, error) {
				return nil, errors.New("mock error")
			})
			defer mock.Reset()
			con, err := l.Accept()
			convey.So(err, convey.ShouldNotEqual, nil)
			convey.So(con, convey.ShouldEqual, nil)
		})

		convey.Convey("acquire token failed", func() {
			mock := gomonkey.ApplyPrivateMethod(l, "acquire", func(*localLimitListener) bool {
				return false
			})
			defer mock.Reset()
			con, err := l.Accept()
			convey.So(err, convey.ShouldEqual, nil)
			conm, ok := con.(*limitListenerConn)
			if !ok {
				return
			}
			convey.So(conm.release, convey.ShouldNotEqual, nil)
		})

	})
}

type mockLicener struct {
}

func (l *mockLicener) Accept() (net.Conn, error) {
	return &net.TCPConn{}, nil
}

func (l *mockLicener) Addr() net.Addr {
	return &net.IPAddr{
		IP:   []byte("127.0.0.1"),
		Zone: "",
	}
}

func (l *mockLicener) Close() error {
	return nil
}

func TestGetIpAndKey(t *testing.T) {
	convey.Convey("test getIpAndKey function", t, func() {
		convey.Convey("ipv4 address with port", func() {
			c := &mockConn{remoteAddr: &net.TCPAddr{IP: net.ParseIP(mockIP), Port: mockPort}}
			ip, key := getIpAndKey(c)
			convey.So(ip, convey.ShouldEqual, mockIP)
			convey.So(key, convey.ShouldEqual, mockIPKey)
		})
		convey.Convey("ipv6 address with port", func() {
			c := &mockConn{remoteAddr: &net.TCPAddr{IP: net.ParseIP("::1"), Port: mockPort}}
			ip, key := getIpAndKey(c)
			convey.So(ip, convey.ShouldEqual, "::1")
			convey.So(key, convey.ShouldEqual, "key-conn-::1")
		})
		convey.Convey("address without port", func() {
			c := &mockConn{remoteAddr: &net.IPAddr{IP: net.ParseIP(mockIP)}}
			ip, key := getIpAndKey(c)
			convey.So(ip, convey.ShouldEqual, "")
			convey.So(key, convey.ShouldEqual, "")
		})
	})
}

func TestLimitListenerConnClose(t *testing.T) {
	convey.Convey("test close of limitListenerConn", t, func() {
		convey.Convey("release and decrement when underlying close succeeds", func() {
			ipCache := cache.New(testCacheSize)
			_, err := ipCache.INCR(mockIPKey, -1)
			convey.So(err, convey.ShouldBeNil)
			released := 0
			conn := &limitListenerConn{
				Conn:    &mockConn{remoteAddr: &net.TCPAddr{IP: net.ParseIP(mockIP), Port: mockPort}},
				release: func() { released++ },
				ipCache: ipCache,
			}
			convey.So(conn.Close(), convey.ShouldBeNil)
			convey.So(released, convey.ShouldEqual, 1)
			counts, err := ipCache.Get(mockIPKey)
			convey.So(err, convey.ShouldBeNil)
			convey.So(counts, convey.ShouldEqual, int64(0))
		})

		convey.Convey("release and decrement even if underlying close failed", func() {
			ipCache := cache.New(testCacheSize)
			_, err := ipCache.INCR(mockIPKey, -1)
			convey.So(err, convey.ShouldBeNil)
			released := 0
			conn := &limitListenerConn{
				Conn: &mockConn{
					remoteAddr: &net.TCPAddr{IP: net.ParseIP(mockIP), Port: mockPort},
					closeErr:   errors.New("use of closed network connection"),
				},
				release: func() { released++ },
				ipCache: ipCache,
			}
			convey.So(conn.Close(), convey.ShouldNotBeNil)
			convey.So(released, convey.ShouldEqual, 1)
			counts, err := ipCache.Get(mockIPKey)
			convey.So(err, convey.ShouldBeNil)
			convey.So(counts, convey.ShouldEqual, int64(0))
		})

		convey.Convey("release and decrement only once when closed twice", func() {
			ipCache := cache.New(testCacheSize)
			_, err := ipCache.INCR(mockIPKey, -1)
			convey.So(err, convey.ShouldBeNil)
			released := 0
			conn := &limitListenerConn{
				Conn:    &mockConn{remoteAddr: &net.TCPAddr{IP: net.ParseIP(mockIP), Port: mockPort}},
				release: func() { released++ },
				ipCache: ipCache,
			}
			convey.So(conn.Close(), convey.ShouldBeNil)
			convey.So(conn.Close(), convey.ShouldBeNil)
			convey.So(released, convey.ShouldEqual, 1)
			counts, err := ipCache.Get(mockIPKey)
			convey.So(err, convey.ShouldBeNil)
			convey.So(counts, convey.ShouldEqual, int64(0))
		})

		convey.Convey("skip decrement when the key is missing", func() {
			ipCache := cache.New(testCacheSize)
			released := 0
			conn := &limitListenerConn{
				Conn:    &mockConn{remoteAddr: &net.TCPAddr{IP: net.ParseIP(mockIP), Port: mockPort}},
				release: func() { released++ },
				ipCache: ipCache,
			}
			convey.So(conn.Close(), convey.ShouldBeNil)
			convey.So(released, convey.ShouldEqual, 1)
			// the key must not be created with -1 by DECR
			_, err := ipCache.Get(mockIPKey)
			convey.So(err, convey.ShouldNotBeNil)
		})

		convey.Convey("skip decrement when the counter is already zero", func() {
			ipCache := cache.New(testCacheSize)
			_, err := ipCache.INCR(mockIPKey, -1)
			convey.So(err, convey.ShouldBeNil)
			_, err = ipCache.DECR(mockIPKey, time.Hour)
			convey.So(err, convey.ShouldBeNil)
			conn := &limitListenerConn{
				Conn:    &mockConn{remoteAddr: &net.TCPAddr{IP: net.ParseIP(mockIP), Port: mockPort}},
				release: func() {},
				ipCache: ipCache,
			}
			convey.So(conn.Close(), convey.ShouldBeNil)
			counts, err := ipCache.Get(mockIPKey)
			convey.So(err, convey.ShouldBeNil)
			convey.So(counts, convey.ShouldEqual, int64(0))
		})

		convey.Convey("underlying close runs on every call while release runs once", func() {
			ipCache := cache.New(testCacheSize)
			_, err := ipCache.INCR(mockIPKey, -1)
			convey.So(err, convey.ShouldBeNil)
			released := 0
			mc := &mockConn{remoteAddr: &net.TCPAddr{IP: net.ParseIP(mockIP), Port: mockPort}}
			conn := &limitListenerConn{
				Conn:    mc,
				release: func() { released++ },
				ipCache: ipCache,
			}
			convey.So(conn.Close(), convey.ShouldBeNil)
			convey.So(conn.Close(), convey.ShouldBeNil)
			convey.So(mc.closeCount, convey.ShouldEqual, 2)
			convey.So(released, convey.ShouldEqual, 1)
		})
	})
}

type mockConn struct {
	closeErr   error
	remoteAddr net.Addr
	closeCount int
}

func (c *mockConn) Read([]byte) (int, error) {
	return 0, io.EOF
}

func (c *mockConn) Write(b []byte) (int, error) {
	return len(b), nil
}

func (c *mockConn) Close() error {
	c.closeCount++
	return c.closeErr
}

func (c *mockConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP(mockIP), Port: mockPort}
}

func (c *mockConn) RemoteAddr() net.Addr {
	return c.remoteAddr
}

func (c *mockConn) SetDeadline(time.Time) error {
	return nil
}

func (c *mockConn) SetReadDeadline(time.Time) error {
	return nil
}

func (c *mockConn) SetWriteDeadline(time.Time) error {
	return nil
}

func TestLimitListenerClose(t *testing.T) {
	convey.Convey("test close of localLimitListener", t, func() {
		convey.Convey("acquire returns false after close instead of panic", func() {
			listener, err := LimitListener(&mockLicener{}, len2, len2, DefaultCacheSize)
			convey.So(err, convey.ShouldBeNil)
			l, ok := listener.(*localLimitListener)
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(l.Close(), convey.ShouldBeNil)
			convey.So(l.acquire(), convey.ShouldBeFalse)
		})

		convey.Convey("close twice does not panic", func() {
			listener, err := LimitListener(&mockLicener{}, len2, len2, DefaultCacheSize)
			convey.So(err, convey.ShouldBeNil)
			l, ok := listener.(*localLimitListener)
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(l.Close(), convey.ShouldBeNil)
			convey.So(l.Close(), convey.ShouldBeNil)
		})

		convey.Convey("release does not block after close", func() {
			listener, err := LimitListener(&mockLicener{}, len2, len2, DefaultCacheSize)
			convey.So(err, convey.ShouldBeNil)
			l, ok := listener.(*localLimitListener)
			convey.So(ok, convey.ShouldBeTrue)
			convey.So(l.acquire(), convey.ShouldBeTrue)
			convey.So(l.Close(), convey.ShouldBeNil)
			done := make(chan struct{})
			go func() {
				l.release()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(time.Second):
				convey.So(false, convey.ShouldBeTrue)
			}
		})

		convey.Convey("concurrent acquire and close do not panic", func() {
			listener, err := LimitListener(&mockLicener{}, maxConnection, maxIPConnection, DefaultCacheSize)
			convey.So(err, convey.ShouldBeNil)
			l, ok := listener.(*localLimitListener)
			convey.So(ok, convey.ShouldBeTrue)
			wg := sync.WaitGroup{}
			for i := 0; i < 10; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for j := 0; j < 100; j++ {
						l.acquire()
					}
				}()
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				_ = l.Close()
			}()
			wg.Wait()
		})
	})
}

func TestLimitListener(t *testing.T) {
	convey.Convey("test new listener function success", t, func() {
		l, err := LimitListener(&mockLicener{}, maxConnection, maxIPConnection, DefaultDataLimit)
		convey.So(l, convey.ShouldNotEqual, nil)
		convey.So(err, convey.ShouldEqual, nil)
	})
	convey.Convey("test new listener function", t, func() {
		_, err := LimitListener(&mockLicener{}, maxConnection+1, maxIPConnection, DefaultDataLimit)
		convey.So(err, convey.ShouldNotEqual, nil)
	})
	convey.Convey("test new listener function", t, func() {
		_, err := LimitListener(&mockLicener{}, maxConnection, maxIPConnection+1, DefaultDataLimit)
		convey.So(err, convey.ShouldNotEqual, nil)
	})
}
