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

package grpc

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"

	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/limiter"
)

const (
	limitTestTotalConn   = 16
	limitTestIPConn      = 2
	limitTestCacheSize   = 128
	limitTestProbeWait   = 200 * time.Millisecond
	limitTestRound       = 2
	limitTestStableTimes = 3
	limitTestH2Preface   = "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"
)

// TestLimitListenerIPLimit verifies that the ip connection limit takes effect on the real gRPC
// accept path and that the counter is released after a rejected connection is closed.
func TestLimitListenerIPLimit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, ctx); err != nil {
		t.Fatalf("init logger failed: %v", err)
	}
	raw, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}
	limited, err := limiter.LimitListener(raw, limitTestTotalConn, limitTestIPConn, limitTestCacheSize)
	if err != nil {
		t.Fatalf("new limit listener failed: %v", err)
	}
	server := grpc.NewServer()
	go func() {
		_ = server.Serve(limited)
	}()
	defer func() {
		server.Stop()
		_ = limited.Close()
	}()

	addr := limited.Addr().String()
	limitTestRounds(t, addr, limitTestIPConn)
}

// limitTestRounds holds conns below the ip limit, polls until an extra conn is rejected, then
// waits for the counter to be released before entering the next round.
func limitTestRounds(t *testing.T, addr string, limit int) {
	for round := 1; round <= limitTestRound; round++ {
		conns := limitTestHold(t, addr, limit-1)
		if !limitTestWaitReject(addr, &conns) {
			t.Fatalf("round %d: connection over ip limit was not rejected", round)
		}
		for _, conn := range conns {
			_ = conn.Close()
		}
		if !limitTestWaitAcceptedTimes(addr, limitTestStableTimes) {
			t.Fatalf("round %d: ip connection counter was not released after rejection", round)
		}
	}
}

// limitTestHold dials n conns and keeps them open.
func limitTestHold(t *testing.T, addr string, n int) []net.Conn {
	conns := make([]net.Conn, 0, n)
	for i := 0; i < n; i++ {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatalf("dial failed: %v", err)
		}
		conns = append(conns, conn)
	}
	return conns
}

// limitTestWaitReject polls until a conn is rejected; accepted probes are held open so that they
// also occupy the limit budget, which makes the rejection deterministic.
func limitTestWaitReject(addr string, conns *[]net.Conn) bool {
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, accepted := limitTestProbe(addr)
		if !accepted {
			return true
		}
		*conns = append(*conns, conn)
		time.Sleep(limitTestProbeWait)
	}
	return false
}

// limitTestWaitAcceptedTimes waits for n consecutive accepted probes, indicating that the counter
// has been released after the previous round.
func limitTestWaitAcceptedTimes(addr string, n int) bool {
	deadline := time.Now().Add(3 * time.Second)
	accepted := 0
	for time.Now().Before(deadline) {
		conn, ok := limitTestProbe(addr)
		if !ok {
			accepted = 0
			time.Sleep(limitTestProbeWait)
			continue
		}
		_ = conn.Close()
		accepted++
		if accepted >= n {
			return true
		}
		time.Sleep(limitTestProbeWait)
	}
	return false
}

// limitTestProbe dials one conn and reports whether it was accepted: an accepted conn replies
// with an HTTP/2 settings frame, while a rejected one is reset by the limiter. The caller owns
// the returned conn when accepted.
func limitTestProbe(addr string) (net.Conn, bool) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, false
	}
	if err = conn.SetDeadline(time.Now().Add(500 * time.Millisecond)); err != nil {
		_ = conn.Close()
		return nil, false
	}
	if _, err = conn.Write([]byte(limitTestH2Preface)); err != nil {
		_ = conn.Close()
		return nil, false
	}
	buf := make([]byte, 1)
	n, err := conn.Read(buf)
	if err != nil || n == 0 {
		_ = conn.Close()
		return nil, false
	}
	return conn, true
}
