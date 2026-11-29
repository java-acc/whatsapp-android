// Author: Ken <kan.zhang-cn@hotmail.com>

package iface

import (
	_struct "ws-go/protocol/entity"

	"github.com/gogf/gf/container/gtype"
)

type INodeProcessor interface {
	ReceiveHandleMessage(messageStruct *_struct.ChatMessage)
}

type IBuildProcessor interface {
	SendBuilder(b NodeBuilder)
}

// 对外提供Api 接口
type INodeApi interface {
	SendNormalAndRead(id, to, participant string, read bool)
	SendAck(id, to, xtype, class, participant string)
	SendReceiptRetry(to, id, participant, t string, count gtype.Int32)
	GetPreKeys(bool, ...string) error
}
