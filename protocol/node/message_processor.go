// Author: Ken <kan.zhang-cn@hotmail.com>

package node

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
	"ws-go/libsignal/protocol"
	"ws-go/protocol/crypto/hkdf"
	entity "ws-go/protocol/entity"
	_interface "ws-go/protocol/iface"
	"ws-go/protocol/newxxmp"
	"ws-go/protocol/utils/promise"

	"ws-go/protocol/waproto"

	"github.com/gogf/gf/container/gtype"
	"github.com/gogf/guuid"
)

const NodeMessage = "message"
const NodeReceipt = "receipt"

type MessageNode struct {
	*BaseNode
	id string
}

// GetMsgId
func (m *MessageNode) GetMsgId() string {
	return m.id
}

//func (m *MessageNode) Builder() ([]byte,error) {
//	return hex.DecodeString("00f8081607faff878617607567005f03051f04fb10e26128b3ca40172ee1020f8a75d310dcf801f80612130d052cfc42330a210539b9b724937542e8e810037c88374d12ecce41190d5787d3e41b4237fa36ac2c1013180022108efefe798e75b2cb8eabcc07bb6de50cc40a64cae881a43f ")
//}

// createParticipants
func createParticipants(cs map[string]protocol.CiphertextMessage) *newxxmp.Node {
	if cs == nil {
		return nil
	}
	/*
	 <participants>
	        <to S="84878185730@s.whatsapp.net">
	            <enc v="2" type="msg">fcb3330a21059a5f4bf5fe65636bb9db7374f60de1b11fcaff0b37286ff9e987768fc4328d6710001800228001b7b0fb33c3cf63254d8627ce3de1fc1067e482831e7eae7712ced3c18cd093da61a997e28db1c5986f8d6edf2c9f1e1f28b6db580f424460b7a24741369b2eabe1300d92b3741d2b5289750adc3f178fce323f15faea30760ef044b566cdb9e77dbb08c163417fec2cf967d7068f697b9eb3a9143ab5668fbf8074aae119ab6f970627ddfa34eebb</enc>
	        </to>
	        <to S="886955754531@s.whatsapp.net">
	            <enc v="2" type="pkmsg">fd00010a3308c7da8305122105edbc1ded0bd98c7ed85db25108dfb3171ceb8f81f409147add01bdec61903e4f1a21052367ac4923657187e382906d0b203449b650e264f2a08002aa9f514492adae5922b301330a2105eb151457ca23b140d3aa888fe51a39a2566ca55a1641cdc6c4a51024205f7c73100018002280014c94e2f027f33157520f2c0e91258f490f4c5a1e4fc439fd75b658bcabedb8c25ec06b19da2f4d36bc74ad50ec89b42ed3c58e991337e2109bd17718732e53bfcf5ee080b0302b9c84dd59700efa5e75cdb871e58e0c4c48e80c81d346983ac02eb4ba6f45c69f2e62cbcbd31ecfb5f0d48adcf811594735d35c677c577c38cb032fcb98c7d4617d289fb1b294063012</enc>
	        </to>
	    </participants>
	*/
	toNodes := &newxxmp.Nodes{}
	for jid, ciphertextMessage := range cs {
		encType := protocol.GetEncTypeString(ciphertextMessage.Type())
		if !strings.Contains(jid, "@s.whatsapp.net") {
			jid += "@s.whatsapp.net"
		}
		// toNode
		toNode := newxxmp.EmptyNode("to")
		toNode.Attributes.AddAttr("jid", jid)
		// encNode
		encNode := newxxmp.EmptyNode("enc")
		encNode.Attributes.AddAttr("v", "2")
		encNode.Attributes.AddAttr("type", encType)
		encNode.SetData(ciphertextMessage.Serialize())
		// add enc node
		toNode.Children.AddNode(encNode)
		// add to node
		toNodes.AddNode(toNode)
	}
	// participants
	return newxxmp.EmptyNode("participants", toNodes)
}

func createSnsParticipants(cs map[string]protocol.CiphertextMessage) *newxxmp.Node {
	if cs == nil {
		return nil
	}
	toNodes := &newxxmp.Nodes{}

	for jid, ciphertextMessage := range cs {
		encType := protocol.GetEncTypeString(ciphertextMessage.Type())
		if !strings.Contains(jid, "@s.whatsapp.net") {
			jid += "@s.whatsapp.net"
		}
		//jid = strings.ReplaceAll(jid, "@s.whatsapp.net", ".0:0@s.whatsapp.net")
		// toNode
		toNode := newxxmp.EmptyNode("to")
		toNode.Attributes.AddAttr("jid", jid)
		// encNode
		encNode := newxxmp.EmptyNode("enc")
		encNode.Attributes.AddAttr("v", "2")
		encNode.Attributes.AddAttr("type", encType)
		encNode.SetData(ciphertextMessage.Serialize())
		// add enc node
		toNode.Children.AddNode(encNode)
		// add to node
		toNodes.AddNode(toNode)
	}
	// participants
	return newxxmp.EmptyNode("participants", toNodes)
}

// createMessageNode
func createMessageNode(msgProtobuf []byte, msg *waproto.Message, senderJID string, to string, veriFiledName uint64, msgType string, c protocol.CiphertextMessage, participants *newxxmp.Node, phash ...string) *MessageNode {
	var encType string
	//return &MessageNode{BaseNode:NewBaseNode()}
	encType = protocol.GetEncTypeString(c.Type())
	// 暂时随机
	id := strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", ""))
	// default promise 超时100秒
	p := &MessageNode{id: id, BaseNode: NewBaseNode()}
	// message node
	messageNode := newxxmp.EmptyNode(NodeMessage)
	messageNode.Attributes.AddAttr("to", to)
	messageNode.Attributes.AddAttr("type", msgType)
	messageNode.Attributes.AddAttr("id", id)
	if veriFiledName != 0 {
		//商业版本
		messageNode.Attributes.AddAttr("verified_name", strconv.FormatUint(veriFiledName, 10))
	}
	// enc node
	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", encType)
	//encNode.SetData(c.Serialize())
	encNode.SetData(c.Serialize())
	// set enc node
	messageNode.Children.AddNode(encNode)
	// message node attr phash
	if len(phash) > 0 && phash[0] != "" {
		messageNode.Attributes.AddAttr("phash", phash[0])
	}
	// message node participants
	if participants != nil {
		messageNode.Children.AddNode(participants)
	}
	if msgType == "revoke" {
		messageNode.Attributes.AddAttr("edit", "7")
	}
	reportingNode := newxxmp.EmptyNode("reporting")
	repotringTokenNode := newxxmp.EmptyNode("reporting_token")
	repotringTokenNode.Attributes.AddAttr("v", "2")
	reportingSecret, _ := generateMsgSecretKey(
		"Report Token", senderJID, id, to,
		msg.GetMessageContextInfo().GetMessageSecret(),
	)
	hasher := hmac.New(sha256.New, reportingSecret)
	hasher.Write(getReportingToken(msgProtobuf))
	repotringTokenNode.SetData(hasher.Sum(nil)[:16])
	reportingNode.Children.AddNode(repotringTokenNode)

	messageNode.Children.AddNode(reportingNode)

	p.Node = messageNode
	return p
}

func generateMsgSecretKey(
	modificationType string, modificationSender string,
	origMsgID string, origMsgSender string, origMsgSecret []byte,
) ([]byte, []byte) {
	origMsgSenderStr := origMsgSender
	modificationSenderStr := modificationSender

	useCaseSecret := make([]byte, 0, len(origMsgID)+len(origMsgSenderStr)+len(modificationSenderStr)+len(modificationType))
	useCaseSecret = append(useCaseSecret, origMsgID...)
	useCaseSecret = append(useCaseSecret, origMsgSenderStr...)
	useCaseSecret = append(useCaseSecret, modificationSenderStr...)
	useCaseSecret = append(useCaseSecret, modificationType...)

	secretKey := hkdf.SHA256(origMsgSecret, nil, useCaseSecret, 32)
	var additionalData []byte
	switch modificationType {
	case "Poll Vote", "Event Response", "":
		additionalData = fmt.Appendf(nil, "%s\x00%s", origMsgID, modificationSenderStr)
	}

	return secretKey, additionalData
}

func generateRandomCallKey() ([]byte, error) {
	callKey := make([]byte, 32)
	_, err := rand.Read(callKey)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random callKey: %v", err)
	}

	return callKey, nil
}

func SendCallNode(to, form string, isvideo bool, c protocol.CiphertextMessage) *MessageNode {

	var encType string
	//return &MessageNode{BaseNode:NewBaseNode()}
	encType = protocol.GetEncTypeString(c.Type())
	// 暂时随机
	id := strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", ""))
	// default promise 超时100秒
	p := &MessageNode{id: id, BaseNode: NewBaseNode()}
	fmt.Println(encType)
	// message node
	callNode := newxxmp.EmptyNode(NodeCall)
	callNode.Attributes.AddAttr("to", to)
	callNode.Attributes.AddAttr("id", generateHex(16))

	offerNode := newxxmp.EmptyNode("offer")
	offerNode.Attributes.AddAttr("call-id", generateHex(8))
	offerNode.Attributes.AddAttr("call-creator", form)

	audioNode := newxxmp.EmptyNode("audio")
	audioNodet := newxxmp.EmptyNode("audio")
	videoNode := newxxmp.EmptyNode("video")

	audioNode.Attributes.AddAttr("rate", "16000")
	audioNode.Attributes.AddAttr("enc", "opus")
	audioNodet.Attributes.AddAttr("enc", "opus")
	audioNodet.Attributes.AddAttr("rate", "8000")

	videoNode.Attributes.AddAttr("orientation", "0")
	videoNode.Attributes.AddAttr("screen_width", "1920")
	videoNode.Attributes.AddAttr("screen_height", "1080")
	videoNode.Attributes.AddAttr("device_orientation", "0")
	videoNode.Attributes.AddAttr("enc", "vp8")
	videoNode.Attributes.AddAttr("dec", "vp8")

	netNode := newxxmp.EmptyNode("net")
	netNode.Attributes.AddAttr("medium", "3")

	capabilityNode := newxxmp.EmptyNode("capability")
	capabilityNode.Attributes.AddAttr("ver", "1")
	capabilityNode.SetData([]byte{1, 4, 255, 131, 207, 4})

	encoptNode := newxxmp.EmptyNode("encopt")
	encoptNode.Attributes.AddAttr("keygen", "2")

	destinationNode := newxxmp.EmptyNode("destination")

	toNode := newxxmp.EmptyNode("to")
	toNode.Attributes.AddAttr("jid", to)

	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", "pkmsg")
	encNode.Attributes.AddAttr("count", "0")
	encNode.SetData(c.Serialize())

	toNode.Children.AddNode(encNode)

	destinationNode.Children.AddNode(toNode)

	if isvideo {
		offerNode.Children.AddNode(videoNode)
	}
	offerNode.Children.AddNode(audioNode)
	offerNode.Children.AddNode(audioNodet)

	offerNode.Children.AddNode(netNode)
	offerNode.Children.AddNode(capabilityNode)
	offerNode.Children.AddNode(encoptNode)
	offerNode.Children.AddNode(destinationNode)

	callNode.Children.AddNode(offerNode)

	p.Node = callNode
	return p
}

func createRevokeMessage(to string, veriFiledName uint64, msgType string, c protocol.CiphertextMessage, participants *newxxmp.Node, phash ...string) *MessageNode {
	var encType string
	//return &MessageNode{BaseNode:NewBaseNode()}
	encType = protocol.GetEncTypeString(c.Type())
	// 暂时随机
	id := strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", ""))
	// default promise 超时100秒
	p := &MessageNode{id: id, BaseNode: NewBaseNode()}
	// message node
	messageNode := newxxmp.EmptyNode(NodeMessage)
	messageNode.Attributes.AddAttr("to", to)
	messageNode.Attributes.AddAttr("type", msgType)
	messageNode.Attributes.AddAttr("id", id)
	if veriFiledName != 0 {
		//商业版本
		messageNode.Attributes.AddAttr("verified_name", strconv.FormatUint(veriFiledName, 10))
	}
	// enc node
	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", encType)
	encNode.SetData(c.Serialize())
	// set enc node
	messageNode.Children.AddNode(encNode)
	// message node attr phash
	if len(phash) > 0 && phash[0] != "" {
		messageNode.Attributes.AddAttr("phash", phash[0])
	}
	// message node participants
	if participants != nil {
		messageNode.Children.AddNode(participants)
	}

	messageNode.Attributes.AddAttr("edit", "7")
	fmt.Println(messageNode)
	p.Node = messageNode
	return p
}

// createIqSnsText 发送动态文本
func CreateIqSnsText(id gtype.Int32, veriFiledName uint64, jidVal string, c protocol.CiphertextMessage, participants *newxxmp.Node, pHash string) *IqNode {
	//<message to='status@broadcast' type='text' id='' phash='2:D8xEQPQ7'><enc v='2' type='skmsg'>内容</enc>
	//<participants><to jid='13166613347.0:0@s.whatsapp.net'/><to jid='8613266881211.0:0@s.whatsapp.net'/></participants>
	//</message>
	// 暂时随机
	// default promise 超时100秒
	//return &MessageNode{BaseNode:NewBaseNode()}
	var encType string
	encType = protocol.GetEncTypeString(protocol.SENDERKEY_TYPE)
	// message node
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeMessage)
	iqNode.Attributes.AddAttr("to", "status@broadcast")
	iqNode.Attributes.AddAttr("type", "text")
	iqNode.Attributes.AddAttr("id", strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", "")))
	if veriFiledName != 0 {
		//商业版本
		iqNode.Attributes.AddAttr("verified_name", strconv.FormatUint(veriFiledName, 10))
	}
	iqNode.Attributes.AddAttr("phash", pHash)
	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", encType)
	encNode.SetData(c.Serialize())
	iqNode.Children.AddNode(encNode)
	if participants != nil {
		iqNode.Children.AddNode(participants)
	}
	i.Node = iqNode
	return i
}

func createImageMessageNode(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, participants *newxxmp.Node, phash ...string) *MessageNode {
	var encType string
	//return &MessageNode{BaseNode:NewBaseNode()}
	encType = protocol.GetEncTypeString(c.Type())
	// 暂时随机
	id := strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", ""))
	// default promise 超时100秒
	p := &MessageNode{id: id, BaseNode: NewBaseNode()}
	// message node
	messageNode := newxxmp.EmptyNode(NodeMessage)
	messageNode.Attributes.AddAttr("to", to)
	messageNode.Attributes.AddAttr("type", msgType)
	messageNode.Attributes.AddAttr("id", id)
	if veriFiledName != 0 {
		//商业版本
		messageNode.Attributes.AddAttr("verified_name", strconv.FormatUint(veriFiledName, 10))
	}
	// enc node
	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", encType)
	encNode.Attributes.AddAttr("mediatype", "image") //image
	encNode.SetData(c.Serialize())
	// set enc node
	messageNode.Children.AddNode(encNode)
	// message node attr phash
	if len(phash) > 0 && phash[0] != "" {
		messageNode.Attributes.AddAttr("phash", phash[0])
	}
	// message node participants
	if participants != nil {
		messageNode.Children.AddNode(participants)
	}

	p.Node = messageNode
	return p
}

func createAudioMessageNode(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, participants *newxxmp.Node, phash ...string) *MessageNode {
	var encType string
	//return &MessageNode{BaseNode:NewBaseNode()}
	encType = protocol.GetEncTypeString(c.Type())
	// 暂时随机
	id := strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", ""))
	// default promise 超时100秒
	p := &MessageNode{id: id, BaseNode: NewBaseNode()}
	// message node
	messageNode := newxxmp.EmptyNode(NodeMessage)
	messageNode.Attributes.AddAttr("to", to)
	messageNode.Attributes.AddAttr("type", msgType)
	messageNode.Attributes.AddAttr("id", id)
	if veriFiledName != 0 {
		//商业版本
		messageNode.Attributes.AddAttr("verified_name", strconv.FormatUint(veriFiledName, 10))
	}
	// enc node
	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", encType)
	encNode.Attributes.AddAttr("mediatype", "ptt") //ptt
	encNode.SetData(c.Serialize())
	// set enc node
	messageNode.Children.AddNode(encNode)
	// message node attr phash
	if len(phash) > 0 && phash[0] != "" {
		messageNode.Attributes.AddAttr("phash", phash[0])
	}
	// message node participants
	if participants != nil {
		messageNode.Children.AddNode(participants)
	}

	p.Node = messageNode
	return p
}

func createDocumentMessageNode(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, participants *newxxmp.Node, phash ...string) *MessageNode {
	var encType string
	//return &MessageNode{BaseNode:NewBaseNode()}
	encType = protocol.GetEncTypeString(c.Type())
	// 暂时随机
	id := strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", ""))
	// default promise 超时100秒
	p := &MessageNode{id: id, BaseNode: NewBaseNode()}
	// message node
	messageNode := newxxmp.EmptyNode(NodeMessage)
	messageNode.Attributes.AddAttr("to", to)
	messageNode.Attributes.AddAttr("type", msgType)
	messageNode.Attributes.AddAttr("id", id)
	if veriFiledName != 0 {
		//商业版本
		messageNode.Attributes.AddAttr("verified_name", strconv.FormatUint(veriFiledName, 10))
	}
	// enc node
	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", encType)
	encNode.Attributes.AddAttr("mediatype", "ptt") //ptt
	encNode.SetData(c.Serialize())
	// set enc node
	messageNode.Children.AddNode(encNode)
	// message node attr phash
	if len(phash) > 0 && phash[0] != "" {
		messageNode.Attributes.AddAttr("phash", phash[0])
	}
	// message node participants
	if participants != nil {
		messageNode.Children.AddNode(participants)
	}

	p.Node = messageNode
	return p
}

// createVideoMessageNode
func createVideoMessageNode(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, participants *newxxmp.Node, phash ...string) *MessageNode {
	var encType string
	//return &MessageNode{BaseNode:NewBaseNode()}
	encType = protocol.GetEncTypeString(c.Type())
	// 暂时随机
	id := strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", ""))
	// default promise 超时100秒
	p := &MessageNode{id: id, BaseNode: NewBaseNode()}
	// message node
	messageNode := newxxmp.EmptyNode(NodeMessage)
	messageNode.Attributes.AddAttr("to", to)
	messageNode.Attributes.AddAttr("type", msgType)
	messageNode.Attributes.AddAttr("id", id)
	if veriFiledName != 0 {
		//商业版本
		messageNode.Attributes.AddAttr("verified_name", strconv.FormatUint(veriFiledName, 10))
	}
	// enc node
	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", encType)
	encNode.Attributes.AddAttr("mediatype", "video") //video
	encNode.SetData(c.Serialize())
	// set enc node
	messageNode.Children.AddNode(encNode)
	// message node attr phash
	if len(phash) > 0 && phash[0] != "" {
		messageNode.Attributes.AddAttr("phash", phash[0])
	}
	// message node participants
	if participants != nil {
		messageNode.Children.AddNode(participants)
	}

	p.Node = messageNode
	return p
}

// createVcardMessageNode
func createVcardMessageNode(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, participants *newxxmp.Node, phash ...string) *MessageNode {
	var encType string
	//return &MessageNode{BaseNode:NewBaseNode()}
	encType = protocol.GetEncTypeString(c.Type())
	// 暂时随机
	id := strings.ToUpper(strings.ReplaceAll(guuid.New().String(), "-", ""))
	// default promise 超时100秒
	p := &MessageNode{id: id, BaseNode: NewBaseNode()}
	// message node
	messageNode := newxxmp.EmptyNode(NodeMessage)
	messageNode.Attributes.AddAttr("to", to)
	messageNode.Attributes.AddAttr("type", msgType)
	messageNode.Attributes.AddAttr("id", id)
	if veriFiledName != 0 {
		//商业版本
		messageNode.Attributes.AddAttr("verified_name", strconv.FormatUint(veriFiledName, 10))
	}
	// enc node
	encNode := newxxmp.EmptyNode("enc")
	encNode.Attributes.AddAttr("v", "2")
	encNode.Attributes.AddAttr("type", encType)
	encNode.Attributes.AddAttr("mediatype", "vcard") //contact
	encNode.SetData(c.Serialize())
	// set enc node
	messageNode.Children.AddNode(encNode)
	// message node attr phash
	if len(phash) > 0 && phash[0] != "" {
		messageNode.Attributes.AddAttr("phash", phash[0])
	}
	// message node participants
	if participants != nil {
		messageNode.Children.AddNode(participants)
	}

	p.Node = messageNode
	return p
}

// MessageProcessor
type MessageProcessor struct {
}

func NewMessageProcessor() *MessageProcessor {
	return &MessageProcessor{}
}
func (m *MessageProcessor) Handle(node *newxxmp.Node) interface{} {
	if node == nil {
		return nil
	}
	tag := node.GetTag()
	switch tag {
	case NodeMessage:
		return m.handleTagMessage(node)
	case NodeReceipt:
		return m.handleTagReceipt(node)
	}

	return nil
}

// handleTagMessage 处理 tag message
func (m *MessageProcessor) handleTagMessage(node *newxxmp.Node) interface{} {
	r := entity.EmptyChatMessage()
	// from
	attrFrom := node.GetAttributeByValue("from")
	r.SetFrom(attrFrom)
	// type
	attrType := node.GetAttributeByValue("type")
	r.SetContextType(attrType)
	// id
	attrId := node.GetAttributeByValue("id")
	r.SetId(attrId)
	// time
	attrTime := node.GetAttributeByValue("t")
	r.SetT(attrTime)
	// participant
	participant := node.GetAttributeByValue("participant")
	r.SetParticipant(participant)
	if node.GetAttributeByValue("participant_lid") != "" {
		r.SetParticipantLid(node.GetAttributeByValue("participant_lid"))
	}
	// sender_lid
	senderLid := node.GetAttributeByValue("sender_lid")
	r.SetSenderLid(senderLid)
	// sender_pn
	senderPn := node.GetAttributeByValue("sender_pn")
	r.SetSenderPn(senderPn)
	// notify
	notify := node.GetAttributeByValue("notify")
	r.SetNotify(notify)

	// enc
	encList := make([]*entity.Enc, 0)
	for _, chaild := range node.GetChildren() {
		if chaild.GetTag() == "enc" {

			encList = append(encList, entity.NewEnc(
				chaild.GetData(),
				chaild.GetAttributeByValue("type"),
				chaild.GetAttributeByValue("v")))
		}
	}
	r.SetEncList(encList)
	// m.ReceiveHandleMessage(r)
	return r
}

// handleTagReceipt 处理 tag Receipt
func (m *MessageProcessor) handleTagReceipt(node *newxxmp.Node) interface{} {
	var id, from, receiptType string
	// 发送 ack receipt
	// id
	id = node.GetAttributeByValue("id")
	// from
	from = node.GetAttributeByValue("from")
	// type
	receiptType = node.GetAttributeByValue("type")
	// participant
	participantAttr := node.GetAttributeByValue("participant")
	// create
	return entity.NewReceipt(from, id, receiptType, participantAttr)
}

// BuildMessage
func (m *MessageProcessor) BuildMessage(msgProtobuf []byte, msg *waproto.Message, senderJid string, to string, veriFiledName uint64, msgType string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, phash ...string) *MessageNode {
	var participantsNode *newxxmp.Node
	if cs != nil {
		// 创建群聊后首次发送需要将秘钥分发给群成员
		participantsNode = createParticipants(cs)
	}
	// create message node
	messageNode := createMessageNode(msgProtobuf, msg, senderJid, to, veriFiledName, msgType, c, participantsNode, phash...)
	return messageNode
}

// BuildMessage
func (m *MessageProcessor) BuildSendCall(to, form string, isvideo bool, msgType string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, phash ...string) *MessageNode {
	/*	var participantsNode *newxxmp.Node
		if cs != nil {
			// 创建群聊后首次发送需要将秘钥分发给群成员
			participantsNode = createParticipants(cs)
		}*/
	// create message node
	messageNode := SendCallNode(to, form, isvideo, c)
	return messageNode
}

// BuildMessage
func (m *MessageProcessor) BuildRevokeMessage(to string, veriFiledName uint64, msgType string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, phash ...string) *MessageNode {
	var participantsNode *newxxmp.Node
	if cs != nil {
		// 创建群聊后首次发送需要将秘钥分发给群成员
		participantsNode = createParticipants(cs)
	}
	// create message node
	messageNode := createRevokeMessage(to, veriFiledName, msgType, c, participantsNode, phash...)
	return messageNode
}

// BuildIqCreateIqSnsText 动态发送文本
func (i *IqProcessor) BuildIqCreateIqSnsText(veriFiledName uint64, jid string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, pHash string) (build *IqNode) {
	iqId := i.iqId()
	var participantsNode *newxxmp.Node
	if cs != nil {
		// 创建群聊后首次发送需要将秘钥分发给群成员
		participantsNode = createSnsParticipants(cs)
	}
	//create
	build = CreateIqSnsText(iqId, veriFiledName, jid, c, participantsNode, pHash)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/

	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqCreateIqSnsText time out id:%d", iqId.Val()))
	})
	return build
}

func (m *MessageProcessor) BuildImageMessage(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, phash ...string) *MessageNode {
	var participantsNode *newxxmp.Node
	if cs != nil {
		// 创建群聊后首次发送需要将秘钥分发给群成员
		participantsNode = createParticipants(cs)
	}
	// create message node
	messageNode := createImageMessageNode(veriFiledName, to, msgType, c, participantsNode, phash...)
	return messageNode
}
func (m *MessageProcessor) BuildAudioMessage(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, phash ...string) *MessageNode {
	var participantsNode *newxxmp.Node
	if cs != nil {
		// 创建群聊后首次发送需要将秘钥分发给群成员
		participantsNode = createParticipants(cs)
	}
	// create message node
	messageNode := createAudioMessageNode(veriFiledName, to, msgType, c, participantsNode, phash...)
	return messageNode
}

func (m *MessageProcessor) BuildDocumentMessage(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, phash ...string) *MessageNode {
	var participantsNode *newxxmp.Node
	if cs != nil {
		// 创建群聊后首次发送需要将秘钥分发给群成员
		participantsNode = createParticipants(cs)
	}
	// create message node
	messageNode := createDocumentMessageNode(veriFiledName, to, msgType, c, participantsNode, phash...)
	return messageNode
}

// BuildVcardMessage
func (m *MessageProcessor) BuildVcardMessage(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, phash ...string) *MessageNode {
	var participantsNode *newxxmp.Node
	if cs != nil {
		// 创建群聊后首次发送需要将秘钥分发给群成员
		participantsNode = createParticipants(cs)
	}
	// create message node
	messageNode := createVcardMessageNode(veriFiledName, to, msgType, c, participantsNode, phash...)
	return messageNode
}

// BuildVideoMessage
func (m *MessageProcessor) BuildVideoMessage(veriFiledName uint64, to, msgType string, c protocol.CiphertextMessage, cs map[string]protocol.CiphertextMessage, phash ...string) *MessageNode {
	var participantsNode *newxxmp.Node
	if cs != nil {
		// 创建群聊后首次发送需要将秘钥分发给群成员
		participantsNode = createParticipants(cs)
	}
	// create message node
	messageNode := createVideoMessageNode(veriFiledName, to, msgType, c, participantsNode, phash...)
	return messageNode
}

// BuildNormalReceipt
func (m MessageProcessor) BuildNormalReceipt(id, to, participant string, read bool) _interface.NodeBuilder {
	return createNormalReceipt(id, to, participant, read)
}

func generateHex(n int) string {
	const hexChars = "0123456789ABCDEF"
	result := make([]byte, n)
	rand.Seed(time.Now().UnixNano())

	for i := range result {
		result[i] = hexChars[rand.Intn(len(hexChars))]
	}

	return string(result)
}
