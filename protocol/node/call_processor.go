// Author: Ken <kan.zhang-cn@hotmail.com>

package node

import (
	"encoding/json"
	"fmt"
	"ws-go/protocol/iface"
	"ws-go/protocol/newxxmp"
)

const NodeCall = "call"

// CallProcessor
type CallProcessor struct {
	iface.IBuildProcessor
}

func NewCallProcessor(b iface.IBuildProcessor) *CallProcessor {
	return &CallProcessor{IBuildProcessor: b}
}

// Handle
func (c *CallProcessor) Handle(node *newxxmp.Node) {
	if node.GetTag() != NodeCall {
		return
	}
	jsonStr, _ := json.Marshal(node)
	fmt.Println(string(jsonStr))
	fmt.Println(node)
	//app.MsgPost(string(jsonStr))
	childNode := node.GetChildrenIndex(0)
	switch childNode.GetTag() {
	case "offer":
		c.handleOffer(node)
	case "terminate":
		c.handleTerminate(node)
	case "offer_notice":
		c.handleofferNotice(node)
	case "relaylatency":
		c.handlerelaylatency(node)
	case "accept":
		c.handleTerminate(node)
	}

}

// handlerelaylatency
func (c *CallProcessor) handlereject(node *newxxmp.Node) {
	// to
	to := node.GetAttributeByValue("from")
	// id
	id := node.GetAttributeByValue("id")
	c.SendBuilder(createAck(id, to, "reject", ClassCall, ""))
}

// handlerelaylatency
func (c *CallProcessor) handleaccept(node *newxxmp.Node) {
	// to
	to := node.GetAttributeByValue("from")
	// id
	id := node.GetAttributeByValue("id")
	c.SendBuilder(createAck(id, to, "accept", ClassCall, ""))
}

// handlerelaylatency
func (c *CallProcessor) handlerelaylatency(node *newxxmp.Node) {
	// to
	to := node.GetAttributeByValue("from")
	// id
	id := node.GetAttributeByValue("id")
	c.SendBuilder(createAck(id, to, "relaylatency", ClassCall, ""))
}

// handleofferNotice
func (c *CallProcessor) handleofferNotice(node *newxxmp.Node) {
	// to
	to := node.GetAttributeByValue("from")
	// id
	id := node.GetAttributeByValue("id")
	c.SendBuilder(createAck(id, to, "offer_notice", ClassCall, ""))
}

// handleTerminate
func (c *CallProcessor) handleTerminate(node *newxxmp.Node) {
	// to
	to := node.GetAttributeByValue("from")
	// id
	id := node.GetAttributeByValue("id")
	c.SendBuilder(createAck(id, to, "terminate", ClassCall, ""))
}

// handleOffer
func (c *CallProcessor) handleOffer(node *newxxmp.Node) {
	offerNode := node.GetChildrenByTag("offer")
	if offerNode == nil {
		return
	}
	offerNode.Children = nil
	// to
	to := node.GetAttributeByValue("from")
	// id
	id := node.GetAttributeByValue("id")

	//v := createReceiptCall(to, id, offerNode)
	//
	v := createAckCall(to, id, node)
	//<ack class="call" id="0C0029B407BBA84863B008D0E9B8069C" to="971509514271@s.whatsapp.net" type="terminate"/>

	//fmt.Println("handleOffer", v.GetString())
	c.SendBuilder(v)
}
