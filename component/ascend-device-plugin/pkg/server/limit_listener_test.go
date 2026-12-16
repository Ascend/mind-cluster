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

package server

import (
	"context"
	"net"
	"os"
	"path"
	"reflect"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"google.golang.org/grpc"

	"Ascend-device-plugin/pkg/common"
	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
)

const (
	limitTestProbeWait   = 200 * time.Millisecond
	limitTestRound       = 2
	limitTestStableTimes = 3
	limitTestH2Preface   = "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"
)

// TestCreateNetListenerLimit verifies the total connection limit on the unix listener created by
// createNetListener and that the counter is released once rejected connections are closed.
func TestCreateNetListenerLimit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, ctx); err != nil {
		t.Fatalf("init logger failed: %v", err)
	}
	tmpDir := t.TempDir()
	verifyStub := gomonkey.ApplyFunc(common.VerifyPathAndPermission,
		func(string, int) (string, bool) {
			return tmpDir, true
		})
	defer verifyStub.Reset()
	watchStub := gomonkey.ApplyMethod(reflect.TypeOf(&common.FileWatch{}), "WatchFile",
		func(*common.FileWatch, string) error {
			return nil
		})
	defer watchStub.Reset()
	lchownStub := gomonkey.ApplyFunc(os.Lchown, func(string, int, int) error {
		return nil
	})
	defer lchownStub.Reset()

	listener, err := createNetListener(&common.FileWatch{}, api.Ascend910)
	if err != nil {
		t.Fatalf("create net listener failed: %v", err)
	}
	server := grpc.NewServer()
	go func() {
		_ = server.Serve(listener)
	}()
	defer func() {
		server.Stop()
		_ = listener.Close()
	}()

	sockPath := path.Join(tmpDir, api.Ascend910+".sock")
	limitTestUnixRounds(t, sockPath, common.MaxConcurrentLimit)
}

// limitTestUnixRounds holds conns below the total limit, polls until an extra conn is rejected,
// then waits for the counter to be released before entering the next round.
func limitTestUnixRounds(t *testing.T, sockPath string, limit int) {
	for round := 1; round <= limitTestRound; round++ {
		conns := limitTestUnixHold(t, sockPath, limit-1)
		if !limitTestUnixWaitReject(sockPath, &conns) {
			t.Fatalf("round %d: connection over total limit was not rejected", round)
		}
		for _, conn := range conns {
			_ = conn.Close()
		}
		if !limitTestUnixWaitAcceptedTimes(sockPath, limitTestStableTimes) {
			t.Fatalf("round %d: connection counter was not released after rejection", round)
		}
	}
}

// limitTestUnixHold dials n conns and keeps them open.
func limitTestUnixHold(t *testing.T, sockPath string, n int) []net.Conn {
	conns := make([]net.Conn, 0, n)
	for i := 0; i < n; i++ {
		conn, err := net.Dial("unix", sockPath)
		if err != nil {
			t.Fatalf("dial failed: %v", err)
		}
		conns = append(conns, conn)
	}
	return conns
}

// limitTestUnixWaitReject polls until a conn is rejected; accepted probes are held open so that
// they also occupy the limit budget, which makes the rejection deterministic.
func limitTestUnixWaitReject(sockPath string, conns *[]net.Conn) bool {
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, accepted := limitTestUnixProbe(sockPath)
		if !accepted {
			return true
		}
		*conns = append(*conns, conn)
		time.Sleep(limitTestProbeWait)
	}
	return false
}

// limitTestUnixWaitAcceptedTimes waits for n consecutive accepted probes, indicating that the
// counter has been released after the previous round.
func limitTestUnixWaitAcceptedTimes(sockPath string, n int) bool {
	deadline := time.Now().Add(3 * time.Second)
	accepted := 0
	for time.Now().Before(deadline) {
		conn, ok := limitTestUnixProbe(sockPath)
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

// limitTestUnixProbe dials one conn and reports whether it was accepted: an accepted conn replies
// with an HTTP/2 settings frame, while a rejected one is closed by the limiter. The caller owns
// the returned conn when accepted.
func limitTestUnixProbe(sockPath string) (net.Conn, bool) {
	conn, err := net.Dial("unix", sockPath)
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
