// Author: Ken <kan.zhang-cn@hotmail.com>

package waproto

import (
	"github.com/golang/protobuf/proto"
)

type WAMessageType int

const (
	_ WAMessageType = iota

	WAMessageTypeText  // text message
	WAMessageTypeSkMsg // SKMSG message
)

// CreateWAMessageText
func CreatePBWAMessageText(context string) ([]byte, error) {
	w := &Message{Conversation: proto.String(context)}
	return proto.Marshal(w)
}

// CreatePBWAMessageNewText 示例（保留作参考）：
//
//	w := &Message{
//		ExtendedTextMessage: &ExtendedTextMessage{
//			ContextInfo: &ContextInfo{MentionedJID: []string{"..."}},
//			Text:        proto.String("@..."),
//		},
//	}

// CreatePBWAMessageSkMsg
func CreatePBWAMessageSkMsg(id string, skMsg []byte) ([]byte, error) {
	w := &Message{
		SenderKeyDistributionMessage: &SenderKeyDistributionMessage{
			GroupID:                             proto.String(id),
			AxolotlSenderKeyDistributionMessage: skMsg,
		},
	}
	return proto.Marshal(w)
}
