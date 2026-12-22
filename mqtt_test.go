package main

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/eclipse/paho.golang/packets"
)

// captureConnect runs StartMQTT against a local listener and returns the
// CONNECT packet it sends.
func captureConnect(t *testing.T, cfg *Config) *packets.Connect {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	cfg.MQTTBroker = "tcp://" + ln.Addr().String()
	cfg.MQTTTopicPrefix = "saic/test/vehicles/VIN"

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = StartMQTT(ctx, cfg, nil, NewHealthCheck(30, parked))
	}()
	defer func() {
		cancel()
		<-done
	}()

	if err := ln.(*net.TCPListener).SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("set accept deadline: %v", err)
	}
	conn, err := ln.Accept()
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	defer conn.Close()
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}
	pkt, err := packets.ReadPacket(conn)
	if err != nil {
		t.Fatalf("read packet: %v", err)
	}
	connect, ok := pkt.Content.(*packets.Connect)
	if !ok {
		t.Fatalf("first packet is %T, want CONNECT", pkt.Content)
	}
	return connect
}

func TestStartMQTTSendsCredentials(t *testing.T) {
	c := captureConnect(t, &Config{MQTTUsername: "saic", MQTTPassword: "s3cret"})
	if !c.UsernameFlag || c.Username != "saic" {
		t.Errorf("username: flag=%v value=%q", c.UsernameFlag, c.Username)
	}
	if !c.PasswordFlag || string(c.Password) != "s3cret" {
		t.Errorf("password: flag=%v value=%q", c.PasswordFlag, c.Password)
	}
}

func TestStartMQTTAnonymousWithoutUsername(t *testing.T) {
	for _, password := range []string{"", "ignored"} {
		c := captureConnect(t, &Config{MQTTPassword: password})
		if c.UsernameFlag || c.PasswordFlag {
			t.Errorf("password %q: want anonymous connect, got username flag=%v password flag=%v",
				password, c.UsernameFlag, c.PasswordFlag)
		}
	}
}
