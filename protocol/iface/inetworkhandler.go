// Author: Ken <kan.zhang-cn@hotmail.com>

package iface

// NetWorkHandler
type NetWorkHandler interface {
	OnHandShakeFailed(err error)
	OnRecvData(d []byte)
	OnConnect()
	OnError(err error)
	OnDisconnect()
}
