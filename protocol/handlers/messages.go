// Author: Ken <kan.zhang-cn@hotmail.com>

package handlers

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"ws-go/libsignal/exception"
	"ws-go/protocol/axolotl"
	"ws-go/protocol/define"
	"ws-go/protocol/entity"
	"ws-go/protocol/iface"
	"ws-go/protocol/node"
	"ws-go/protocol/waproto"

	"github.com/gogf/gf/container/gmap"
	"github.com/golang/protobuf/proto"
)

// NewChatMessageHandler 创建 chat message handler
func NewChatMessageHandler(axolotl *axolotl.Manager, api iface.INodeApi) iface.Handler {
	handler := &ChatMessageHandler{
		baseHandler: newBaseHandler(define.HandlerChatMessage, 10),
		NodeApi:     api,
		Axolotl:     axolotl,
		retryList:   gmap.NewStrAnyMap(true),
	}
	// run loop queue
	go handler.LoopQueue()
	return handler
}

// ChatMessageHandler 对聊天消息进行处理
type ChatMessageHandler struct {
	*baseHandler
	NodeApi iface.INodeApi
	Axolotl *axolotl.Manager
	// 重试列表
	retryList *gmap.StrAnyMap
}

// AddHandleTask add chat message decrypt task
func (c *ChatMessageHandler) AddHandleTask(i interface{}) error {
	// nil ptr
	if i == nil {
		return errors.New("Tasks cannot be empty")
	}
	// Is not the handler's processing object
	if _, ok := i.(*entity.ChatMessage); !ok {
		return errors.New("Is not the handler's processing object")
	}
	// add queue
	c.Add(i)
	return nil
}

// Close
func (c *ChatMessageHandler) Close() {
	c.baseHandler.Close()
}

// LoopQueue
func (c *ChatMessageHandler) LoopQueue() {
	defer func() {
		if r := recover(); r != nil {
			//打印错误堆栈信息
			log.Printf("LoopQueue panic: %v\n", r)
		}
	}()
	for {
		v := c.queue.Pop()
		if v == nil {
			if !c.queueClose {
				c.queue.Close()
			}
			break
		} else {
			// chat message
			if message, ok := v.(*entity.ChatMessage); ok {
				c.handleChatMessage(message)
			}
			// wa message
			if wamessage, ok := v.(*proto.Message); ok {
				_ = wamessage
			}

		}
	}
}

// sendRetry
func (c *ChatMessageHandler) sendRetry(message *entity.ChatMessage) {
	defer func() {
		if r := recover(); r != nil {
			//打印错误堆栈信息
			log.Printf("sendRetry panic: %v\n", r)
		}
	}()
	var retryInfo *entity.RetryInfo
	//moreNode := &newxxmp.Nodes{}
	// message content
	id := message.Id()
	to := message.From()
	if message.SenderLid() != "" {
		to = message.SenderLid()
	}
	participant := message.Participant()
	if message.ParticipantLid() != "" {
		participant = message.ParticipantLid()
	}
	t := message.T()
	// get retry info
	if !c.retryList.Contains(id) {
		// save retry info
		c.retryList.Set(id, entity.NewRetryInfo(nil, message))
	}
	retryInfo = c.retryList.Get(id).(*entity.RetryInfo)
	// 超过五次解密失败
	if retryInfo.Count().Val() >= 5 {
		// remove retry
		fmt.Println("remove retry")
		c.retryList.Remove(message.Id())
		c.NodeApi.SendNormalAndRead(message.Id(), message.From(), message.Participant(), true)
		return
	}
	// send retry
	retryInfo.Count().Add(1)
	if retryInfo.Count().Val() == 1 {
		// send UnavailableMessageRequest
	}
	// SendReceiptRetry
	c.NodeApi.SendReceiptRetry(to, id, participant, t, *retryInfo.Count())
	// c.NodeApi.SendAck(message.Id(), message.From(), message.ContextType(), "message", message.Participant())
}

// 消息回调
func (c *ChatMessageHandler) handleWaMessage(decryptedData []byte, msgInfo *entity.ChatMessage) {
	// remove retry
	c.retryList.Remove(msgInfo.Id())
	// unmarshal
	message := &waproto.Message{}
	err := proto.Unmarshal(decryptedData, message)
	if err != nil {
		log.Println("ReceiveHandleMessage unmarshal error", err)
		return
	}
	// 群聊 SenderKeyDistributionMessage
	if skmsg := message.GetSenderKeyDistributionMessage(); skmsg != nil {
		groupId := node.NewJid(skmsg.GetGroupID())
		participant := node.NewJid(msgInfo.Participant())
		c.Axolotl.ProcessGroupSession(
			groupId.RawId(), participant.RawId(), skmsg.GetAxolotlSenderKeyDistributionMessage())
	}
	if message.GetExtendedTextMessage() != nil && message.GetExtendedTextMessage().GetText() != "" {
		v := message.ExtendedTextMessage.GetText()
		message.Conversation = &v
	}

	// 文本消息
	if message.GetConversation() != "" {
		log.Println("收到消息 Msg:", message.GetConversation())
	}
	// set content
	msgInfo.SetContent(message)
	//set message
	msgInfo.SetMessage(message)
	// send receipt
	if msgInfo.SenderLid() != "" {
		c.NodeApi.SendNormalAndRead(msgInfo.Id(), msgInfo.SenderLid(), msgInfo.Participant(), true)
	} else {
		c.NodeApi.SendNormalAndRead(msgInfo.Id(), msgInfo.From(), msgInfo.Participant(), true)
	}
	// notify
	c.notify(msgInfo)
}

// chatMessageDecryptFailure 解密失败
func (c *ChatMessageHandler) chatMessageDecryptFailure(message *entity.ChatMessage, err error) {
	defer func() {
		if r := recover(); r != nil {
			//打印错误堆栈信息
			log.Printf("chatMessageDecryptFailure panic: %v\n", r)
		}
	}()
	log.Println("handleDecryptFailure", err)
	// 统一处理错误
	switch err.(type) {
	case *exception.NoSessionException:
		add := (err.(*exception.NoSessionException)).Addr()
		err := c.NodeApi.GetPreKeys(false, add)
		if err != nil {
			return
		}
		c.handleChatMessage(message)
	case *exception.NoValidSessions:
		// 发送重试
		c.sendRetry(message)
	default:
		// 发送重试
		c.sendRetry(message)
	}
}

// handleChatMessage
func (c *ChatMessageHandler) handleChatMessage(message *entity.ChatMessage) {
	// not deal with @newsletter and @broadcast, directly send normal and read
	if strings.Contains(message.From(), "@newsletter") {
		log.Println("ReceiveHandleMessage not deal with @newsletter , directly send ack")
		// should be send Ack
		// c.NodeApi.SendNormalAndRead(message.Id(), message.From(), message.Participant(), true)
		c.NodeApi.SendAck(message.Id(), message.From(), message.ContextType(), "message", message.Participant())
		return
	}
	if strings.Contains(message.From(), "status@broadcast") {
		log.Println("ReceiveHandleMessage not deal with @broadcast, directly send normal and read")
		if message.SenderLid() != "" {
			c.NodeApi.SendNormalAndRead(message.Id(), message.SenderLid(), message.Participant(), false)
		} else {
			c.NodeApi.SendNormalAndRead(message.Id(), message.From(), message.Participant(), false)
		}
		return
	}
	if message == nil || len(message.EncList()) <= 0 {
		return
	}
	// decrypt enc array
	for _, enc := range message.EncList() {
		// decrypt
		//wslog.GetLogger().Debug("ReceiveHandleMessage:data", hex.EncodeToString(enc.Data()))
		var jid node.JId
		if message.SenderPn() != "" {
			jid = node.NewJid(message.SenderPn())
		} else {
			jid = node.NewJid(message.From())
		}
		participant := node.NewJid(message.Participant())
		decryptedData, err := c.Axolotl.Decrypt(jid.RawId(), participant.RawId(), enc.Data(), enc.EncType())
		if err != nil {
			c.chatMessageDecryptFailure(message, err)
			break
		}
		// 解密成功发送
		//log.Println("ReceiveHandleMessage decrypt:", hex.EncodeToString(decryptedData))
		// handle
		c.handleWaMessage(decryptedData, message)
	}
}
