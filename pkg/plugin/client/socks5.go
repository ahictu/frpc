// Copyright 2017 fatedier, fatedier@gmail.com
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package client

import (
	"context"
	"fmt"
	"io"
	"net"
	"time"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/util/xlog"
)

func init() {
	Register("socks5", NewSocks5Plugin)
}

type Socks5Plugin struct {
	name    string
	options v1.Socks5PluginOptions
	xl      *xlog.Logger
}

func NewSocks5Plugin(pluginCtx PluginContext, options v1.ClientPluginOptions) (Plugin, error) {
	socks5Opts, ok := options.(*v1.Socks5PluginOptions)
	if !ok {
		return nil, fmt.Errorf("invalid socks5 plugin options")
	}

	return &Socks5Plugin{
		name:    pluginCtx.Name,
		options: *socks5Opts,
		xl:      xlog.FromContextSafe(context.Background()),
	}, nil
}

func (p *Socks5Plugin) Name() string {
	return p.name
}

func (p *Socks5Plugin) Handle(ctx context.Context, connInfo *ConnectionInfo) {
	defer connInfo.Conn.Close()

	xl := p.xl
	xl.Debugf("socks5 plugin handle connection from %s", connInfo.SrcAddr.String())

	// Simple SOCKS5 server implementation
	if err := p.handleSocks5(connInfo); err != nil {
		xl.Errorf("socks5 plugin handle error: %v", err)
	}
}

func (p *Socks5Plugin) handleSocks5(connInfo *ConnectionInfo) error {
	xl := p.xl
	conn := connInfo.Conn

	// SOCKS5 handshake
	buf := make([]byte, 256)

	// Read version and methods
	n, err := conn.Read(buf[:2])
	if err != nil || n != 2 {
		return fmt.Errorf("read version and methods failed: %v", err)
	}

	version := buf[0]
	if version != 5 {
		return fmt.Errorf("unsupported SOCKS version: %d", version)
	}

	nmethods := int(buf[1])
	if nmethods > 0 {
		_, err = conn.Read(buf[:nmethods])
		if err != nil {
			return fmt.Errorf("read methods failed: %v", err)
		}
	}

	// Send response (no authentication required)
	_, err = conn.Write([]byte{5, 0})
	if err != nil {
		return fmt.Errorf("send auth response failed: %v", err)
	}

	// Read connection request
	n, err = conn.Read(buf[:4])
	if err != nil || n != 4 {
		return fmt.Errorf("read connection request failed: %v", err)
	}

	cmd := buf[1]
	if cmd != 1 { // CONNECT
		conn.Write([]byte{5, 7, 0, 1, 0, 0, 0, 0, 0, 0}) // Command not supported
		return fmt.Errorf("unsupported command: %d", cmd)
	}

	addrType := buf[3]
	var host string
	var port int

	switch addrType {
	case 1: // IPv4
		n, err = conn.Read(buf[:6])
		if err != nil || n != 6 {
			return fmt.Errorf("read IPv4 address failed: %v", err)
		}
		host = net.IPv4(buf[0], buf[1], buf[2], buf[3]).String()
		port = int(buf[4])<<8 + int(buf[5])
	case 3: // Domain name
		n, err = conn.Read(buf[:1])
		if err != nil || n != 1 {
			return fmt.Errorf("read domain length failed: %v", err)
		}
		domainLen := int(buf[0])
		n, err = conn.Read(buf[:domainLen+2])
		if err != nil || n != domainLen+2 {
			return fmt.Errorf("read domain failed: %v", err)
		}
		host = string(buf[:domainLen])
		port = int(buf[domainLen])<<8 + int(buf[domainLen+1])
	case 4: // IPv6
		n, err = conn.Read(buf[:18])
		if err != nil || n != 18 {
			return fmt.Errorf("read IPv6 address failed: %v", err)
		}
		host = net.IP(buf[:16]).String()
		port = int(buf[16])<<8 + int(buf[17])
	default:
		conn.Write([]byte{5, 8, 0, 1, 0, 0, 0, 0, 0, 0}) // Address type not supported
		return fmt.Errorf("unsupported address type: %d", addrType)
	}

	xl.Debugf("socks5 connect to %s:%d", host, port)

	// Connect to target
	targetAddr := fmt.Sprintf("%s:%d", host, port)
	targetConn, err := net.DialTimeout("tcp", targetAddr, 10*time.Second)
	if err != nil {
		conn.Write([]byte{5, 1, 0, 1, 0, 0, 0, 0, 0, 0}) // General SOCKS server failure
		return fmt.Errorf("connect to target failed: %v", err)
	}
	defer targetConn.Close()

	// Send success response
	_, err = conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	if err != nil {
		return fmt.Errorf("send success response failed: %v", err)
	}

	// Start proxying
	xl.Debugf("socks5 proxy established: %s <-> %s", connInfo.SrcAddr.String(), targetAddr)
	go func() {
		defer conn.Close()
		defer targetConn.Close()
		io.Copy(conn, targetConn)
	}()
	io.Copy(targetConn, conn)
	xl.Debugf("socks5 proxy closed: %s <-> %s", connInfo.SrcAddr.String(), targetAddr)

	return nil
}

func (p *Socks5Plugin) Close() error {
	return nil
}
