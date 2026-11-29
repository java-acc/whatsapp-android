// Author: Ken <kan.zhang-cn@hotmail.com>

package iface

import "net"

type INetWork interface {
	GetConn() net.Conn
	SetConn(c net.Conn)
}
