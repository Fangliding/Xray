package mux_test

import (
	"fmt"
	"io"
	stdnet "net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/uuid"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf/serial"
	_ "github.com/xtls/xray-core/main/distro/all"
	"github.com/xtls/xray-core/mod/modtest"
	"github.com/xtls/xray-core/testing/servers/tcp"
	"golang.org/x/sync/errgroup"
)

func startInstanceFromJSON(t *testing.T, jsonCfg string) *core.Instance {
	t.Helper()
	pbCfg, err := serial.LoadJSONConfig(strings.NewReader(jsonCfg))
	if err != nil {
		t.Fatalf("LoadJSONConfig failed: %v", err)
	}
	inst, err := core.New(pbCfg)
	if err != nil {
		t.Fatalf("core.New failed: %v", err)
	}
	if err := inst.Start(); err != nil {
		inst.Close()
		t.Fatalf("inst.Start failed: %v", err)
	}
	t.Cleanup(func() {
		inst.Close()
	})
	return inst
}

func startCountingProxy(t *testing.T, targetPort net.Port) (net.Port, *atomic.Int32) {
	t.Helper()
	ln, err := stdnet.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen failed: %v", err)
	}
	t.Cleanup(func() { ln.Close() })

	var count atomic.Int32
	targetAddr := fmt.Sprintf("127.0.0.1:%d", targetPort)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			count.Add(1)
			go func(src stdnet.Conn) {
				defer src.Close()
				dst, err := stdnet.Dial("tcp", targetAddr)
				if err != nil {
					return
				}
				defer dst.Close()
				go io.Copy(dst, src)
				io.Copy(src, dst)
			}(c)
		}
	}()
	return net.Port(ln.Addr().(*stdnet.TCPAddr).Port), &count
}

func runConcurrentTCPChecks(t *testing.T, entryPort net.Port, count int) {
	t.Helper()
	var errg errgroup.Group
	for i := 0; i < count; i++ {
		errg.Go(modtest.TestTCPConn(entryPort, 10240, time.Second*5))
	}
	if err := errg.Wait(); err != nil {
		t.Fatalf("concurrent TCP checks failed: %v", err)
	}
}

func TestGlobalMuxShadowsocksJSON(t *testing.T) {
	tcpServer := tcp.Server{
		MsgProcessor: modtest.Xor,
	}
	dest, err := tcpServer.Start()
	common.Must(err)
	defer tcpServer.Close()

	serverPort := tcp.PickPort()
	proxyPort, connCount := startCountingProxy(t, serverPort)
	clientPort := tcp.PickPort()

	serverJSON := fmt.Sprintf(`{
		"log": {"loglevel": "warning"},
		"inbounds": [{
			"listen": "127.0.0.1",
			"port": %d,
			"protocol": "shadowsocks",
			"settings": {
				"method": "aes-128-gcm",
				"password": "test-mux-password",
				"network": "tcp,udp"
			}
		}],
		"outbounds": [{"protocol": "freedom"}]
	}`, serverPort)

	clientJSON := fmt.Sprintf(`{
		"log": {"loglevel": "warning"},
		"inbounds": [{
			"listen": "127.0.0.1",
			"port": %d,
			"protocol": "dokodemo-door",
			"settings": {
				"address": "%s",
				"port": %d,
				"network": "tcp"
			}
		}],
		"outbounds": [{
			"protocol": "shadowsocks",
			"settings": {
				"address": "127.0.0.1",
				"port": %d,
				"method": "aes-128-gcm",
				"password": "test-mux-password"
			},
			"mux": {
				"enabled": true,
				"concurrency": 8
			}
		}]
	}`, clientPort, dest.Address.String(), dest.Port, proxyPort)

	startInstanceFromJSON(t, serverJSON)
	startInstanceFromJSON(t, clientJSON)

	// Warm up one connection so the mux worker is ready, then send 5 concurrent ones.
	if err := modtest.TestTCPConn(clientPort, 1024, time.Second*5)(); err != nil {
		t.Fatalf("warmup TCP check failed: %v", err)
	}
	runConcurrentTCPChecks(t, clientPort, 5)
	if got := connCount.Load(); got != 1 {
		t.Fatalf("expected 1 multiplexed connection for 6 client connections, got %d", got)
	}
}

func TestGlobalMuxVMessJSON(t *testing.T) {
	tcpServer := tcp.Server{
		MsgProcessor: modtest.Xor,
	}
	dest, err := tcpServer.Start()
	common.Must(err)
	defer tcpServer.Close()

	userID := uuid.New()
	serverPort := tcp.PickPort()
	proxyPort, connCount := startCountingProxy(t, serverPort)
	clientPort := tcp.PickPort()

	serverJSON := fmt.Sprintf(`{
		"log": {"loglevel": "warning"},
		"inbounds": [{
			"listen": "127.0.0.1",
			"port": %d,
			"protocol": "vmess",
			"settings": {
				"clients": [{"id": "%s"}]
			}
		}],
		"outbounds": [{"protocol": "freedom"}]
	}`, serverPort, userID.String())

	clientJSON := fmt.Sprintf(`{
		"log": {"loglevel": "warning"},
		"inbounds": [{
			"listen": "127.0.0.1",
			"port": %d,
			"protocol": "dokodemo-door",
			"settings": {
				"address": "%s",
				"port": %d,
				"network": "tcp"
			}
		}],
		"outbounds": [{
			"protocol": "vmess",
			"settings": {
				"address": "127.0.0.1",
				"port": %d,
				"id": "%s",
				"security": "aes-128-gcm"
			},
			"mux": {
				"enabled": true,
				"concurrency": 8
			}
		}]
	}`, clientPort, dest.Address.String(), dest.Port, proxyPort, userID.String())

	startInstanceFromJSON(t, serverJSON)
	startInstanceFromJSON(t, clientJSON)

	if err := modtest.TestTCPConn(clientPort, 1024, time.Second*5)(); err != nil {
		t.Fatalf("warmup TCP check failed: %v", err)
	}
	runConcurrentTCPChecks(t, clientPort, 5)
	if got := connCount.Load(); got != 1 {
		t.Fatalf("expected 1 multiplexed connection for 6 client connections, got %d", got)
	}
}
