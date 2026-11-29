// Author: Ken <kan.zhang-cn@hotmail.com>

package node

import "ws-go/protocol/newxxmp"

type IbNode struct {
	*BaseNode
}

// create UnifiedSession ib node
func createUnifiedSession(sid string) *IbNode {
	/*
		<chatstate to="8613266881211-1619081389@g.us">
		    <paused/>
		</chatstate>
	*/
	c := &IbNode{BaseNode: NewBaseNode()}
	ibNode := newxxmp.EmptyNode("ib")
	// unifiedSession node
	unifiedSessionNode := newxxmp.EmptyNode("unified_session")
	// set id into unifiedSession node attribute
	unifiedSessionNode.Attributes.AddAttr("id", sid)
	// add unifiedSession node into ib node
	ibNode.Children.AddNode(unifiedSessionNode)

	c.Node = ibNode

	return c
}
