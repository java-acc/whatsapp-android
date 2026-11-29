// Author: Ken <kan.zhang-cn@hotmail.com>

package store

import (
	"ws-go/libsignal/groups/state/record"
	"ws-go/libsignal/protocol"
)

type SenderKey interface {
	StoreSenderKey(senderKeyName *protocol.SenderKeyName, keyRecord *record.SenderKey)
	LoadSenderKey(senderKeyName *protocol.SenderKeyName) *record.SenderKey
}
