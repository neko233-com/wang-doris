// Independent synthetic direct-BE HTTP peer over native verified TLS1.3.
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"time"
)

func peer(raw *net.TCPConn, cfg *tls.Config, mode string) error {
	defer raw.Close()
	_ = raw.SetDeadline(time.Now().Add(3 * time.Second))
	conn := tls.Server(raw, cfg)
	err := conn.Handshake()
	if mode == "wrong_ca" || mode == "wrong_name" {
		if err != nil {
			return nil
		}
		return fmt.Errorf("unexpected trusted handshake")
	}
	if err != nil {
		return err
	}
	if conn.ConnectionState().Version != tls.VersionTLS13 || conn.ConnectionState().NegotiatedProtocol != "http/1.1" {
		return fmt.Errorf("TLS/ALPN mismatch")
	}
	req, err := http.ReadRequest(bufio.NewReader(conn))
	if err != nil {
		return err
	}
	defer req.Body.Close()
	if req.Method != "PUT" || req.URL.Path != "/api/game/events/_stream_load" || req.URL.RawQuery != "" || req.Header.Get("Authorization") != "Basic "+base64.StdEncoding.EncodeToString([]byte("fixture:synthetic-fixture")) || req.Header.Get("label") != "match-1" || req.Header.Get("format") != "json" || req.Header.Get("strict_mode") != "true" || req.Header.Get("max_filter_ratio") != "0" || req.Header.Get("timeout") != "3" || req.Header.Get("read_json_by_line") != "true" || req.Header.Get("Content-Type") != "application/json" || req.Header.Get("Expect") != "" || req.ContentLength < 1 || req.ContentLength > 64 {
		return fmt.Errorf("bad request policy")
	}
	data, err := io.ReadAll(io.LimitReader(req.Body, 65))
	if err != nil || string(data) != "{\"id\":1,\"name\":\"茶\"}\n" {
		return fmt.Errorf("bad body")
	}
	write := func(v string) error { _, e := io.WriteString(conn, v); return e }
	reply := func(status, headers, body string) error {
		return write("HTTP/1.1 " + status + "\r\n" + headers + "Content-Length: " + strconv.Itoa(len(body)) + "\r\n\r\n" + body)
	}
	success := `{"Status":"Success","Label":"match-1","TxnId":9007199254740993,"NumberTotalRows":1,"NumberLoadedRows":1,"NumberFilteredRows":0,"NumberUnselectedRows":0}`
	switch mode {
	case "ok":
		err = reply("200 OK", "Content-Type: application/json\r\n", success)
	case "pending":
		err = reply("200 OK", "Content-Type: application/json\r\n", `{"Status":"Publish Timeout","Label":"match-1","TxnId":1,"NumberTotalRows":1,"NumberLoadedRows":1,"NumberFilteredRows":0,"NumberUnselectedRows":0}`)
	case "redirect":
		err = reply("307 Temporary Redirect", "Location: https://wrong.example.test/\r\n", "")
	case "overflow":
		err = reply("200 OK", "", `{"Status":"Success","Label":"match-1","TxnId":9223372036854775808,"NumberTotalRows":1,"NumberLoadedRows":1,"NumberFilteredRows":0,"NumberUnselectedRows":0}`)
	case "duplicate":
		err = reply("200 OK", "", `{"Status":"Success","Label":"match-1","L\u0061bel":"match-1"}`)
	case "status":
		err = reply("500 Internal Server Error", "", "PRIVATE_SERVER_ERROR")
	case "coding":
		err = reply("200 OK", "Content-Encoding: gzip\r\n", success)
	case "truncated":
		err = write("HTTP/1.1 200 OK\r\nContent-Length: 100\r\n\r\n{}")
		return err
	case "timeout":
		time.Sleep(250 * time.Millisecond)
	default:
		return fmt.Errorf("invalid fixture mode")
	}
	if err != nil {
		return err
	}
	_ = conn.Close()
	return nil
}
func run(bin, mode string, cfg *tls.Config) error {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer listener.Close()
	noDial := mode == "insecure" || mode == "bad_auth" || mode == "bad_table"
	_ = listener.SetDeadline(time.Now().Add(4 * time.Second))
	if noDial {
		_ = listener.SetDeadline(time.Now().Add(300 * time.Millisecond))
	}
	done := make(chan error, 1)
	go func() {
		c, e := listener.AcceptTCP()
		if noDial {
			if e == nil {
				c.Close()
				done <- fmt.Errorf("preflight refusal dialed")
			} else if v, ok := e.(net.Error); ok && v.Timeout() {
				done <- nil
			} else {
				done <- e
			}
			return
		}
		if e != nil {
			done <- e
			return
		}
		if e = peer(c, cfg, mode); e != nil {
			done <- e
			return
		}
		_ = listener.SetDeadline(time.Now().Add(80 * time.Millisecond))
		c, e = listener.AcceptTCP()
		if e == nil {
			c.Close()
			done <- fmt.Errorf("unexpected replay")
			return
		}
		if v, ok := e.(net.Error); !ok || !v.Timeout() {
			done <- e
			return
		}
		done <- nil
	}()
	ca := "/bench/ca.der"
	if mode == "wrong_ca" {
		ca = "/bench/wrong.der"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, mode, listener.Addr().String(), ca)
	output, e := cmd.CombinedOutput()
	if e != nil {
		return fmt.Errorf("client %s: %v", mode, e)
	}
	if string(output) != "PASS "+mode+"\n" {
		return fmt.Errorf("unexpected client receipt %s", mode)
	}
	if e = <-done; e != nil {
		return e
	}
	fmt.Println(mode, "PASS")
	return nil
}
func main() {
	if len(os.Args) != 2 {
		panic("client path required")
	}
	cert, err := tls.LoadX509KeyPair("/bench/server.pem", "/bench/server.key")
	if err != nil {
		panic(err)
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"http/1.1"}}
	for _, mode := range []string{"ok", "pending", "wrong_ca", "wrong_name", "insecure", "bad_auth", "bad_table", "redirect", "overflow", "duplicate", "status", "coding", "truncated", "timeout"} {
		if err = run(os.Args[1], mode, cfg); err != nil {
			panic(err)
		}
	}
}
