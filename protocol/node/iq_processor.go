// Author: Ken <kan.zhang-cn@hotmail.com>

package node

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"ws-go/libsignal/keys/identity"
	"ws-go/libsignal/state/record"
	"ws-go/libsignal/util/bytehelper"
	entity "ws-go/protocol/entity"
	_interface "ws-go/protocol/iface"
	"ws-go/protocol/newxxmp"
	"ws-go/protocol/utils"
	promise "ws-go/protocol/utils/promise"
	"ws-go/protocol/waproto"

	"github.com/gogf/gf/container/gmap"
	"github.com/gogf/gf/container/gtype"
	"github.com/gogf/gf/container/gvar"
	"github.com/gogf/gf/os/gtimer"
	"github.com/gogf/guuid"
	"github.com/golang/protobuf/proto"
)

const (
	NodeIq            = "iq"
	NodeConfig        = "config"
	IQ_PREKEYS_RESULT = "iq_prekeys_result"
)

var (
	IdNotExistError = errors.New("id does not exist")
)

// IqNode
type IqNode struct {
	d []byte
	*newxxmp.Node
	id          int32 // iqId
	compression bool
	promise     *promise.Promise

	// result
	addGroup     *entity.AddGroup
	preKeys      []*entity.USerPreKeys
	groupInfo    *entity.GroupInfo
	syncContacts entity.USyncContacts
	pictureInfo  *entity.PictureInfo
	inviteCode   string
	userStatus   *entity.UserStatus
	mediaConn    *entity.MediaConn
	qr           *entity.Qr
	errorEntity  *entity.ErrorEntity
	groupAdmin   *entity.GroupAdmin
	verifiedName *waproto.VerifiedName
	categories   *entity.Categories
}

func (i *IqNode) GetIqId() int32 {
	return i.id
}

// SetNewListenHandler 用于回调 无阻塞
func (i *IqNode) SetNewListenHandler(handler *_interface.PromiseHandler) {
	if i.promise == nil && handler == nil {
		return
	}
	// 回调成功
	if handler.SuccessFunc != nil {
		i.promise.Then(func(data promise.Any) promise.Any {
			handler.SuccessFunc(data)
			return nil
		})
	}
	// 回调报错
	if handler.FailureFunc != nil {
		i.promise.Catch(func(err error) error {
			handler.FailureFunc(err)
			return err
		})
	}
}

// SetCallBack 用于回调 无阻塞
func (i *IqNode) SetListenHandler(success func(any promise.Any), failure func(err error)) {
	if i.promise == nil {
		return
	}
	// 回调成功
	if success != nil {
		i.promise.Then(func(data promise.Any) promise.Any {
			success(data)
			return nil
		})
	}
	// 回调报错
	if failure != nil {
		i.promise.Catch(func(err error) error {
			failure(err)
			return err
		})
	}
}

// GetResult waiting result return  thread blocking
func (i *IqNode) GetResult() (promise.Any, error) {

	if i.promise == nil {
		fmt.Println("promise is nil")
		return nil, errors.New("not set promise")
	}
	fmt.Println("promise await")
	// return i.promise.Await()
	res, err := i.promise.Await()
	fmt.Printf("promise result: %+v, type: %T\n", res, res)
	return res, err
}
func (i *IqNode) SetPromise(p *promise.Promise) {
	i.promise = p
}
func (i *IqNode) GetPromise() *promise.Promise {
	return i.promise
}

// Process 请求之后需要回调
func (i *IqNode) Process(node *newxxmp.Node) {
	if i.preKeys == nil {
		i.preKeys = make([]*entity.USerPreKeys, 0)
	}
	// 检查是否为nil
	if node.CheckNil() {
		return
	}

	iqType := node.GetAttribute("type").Value()
	switch iqType {
	case "result":
		i.handleResult(node)
		break
	case "error":
		i.handleError(node)
		break
	}

	// TODO 处理完成后 需要回调
	fmt.Println("check is need to Call back")
	if i.promise != nil {
		fmt.Println("need to Call back ==> ", i.preKeys)
		i.promise.SuccessResolve(entity.IqResult{
			PreKeys:         i.preKeys,
			GroupInfo:       i.groupInfo,
			Invite:          i.inviteCode,
			USyncContacts:   i.syncContacts,
			AddGroupMembers: i.addGroup,
			PictureInfo:     i.pictureInfo,
			UserStatus:      i.userStatus,
			MediaConn:       i.mediaConn,
			Qr:              i.qr,
			ErrorEntity:     i.errorEntity,
			GroupAdmin:      i.groupAdmin,
			VerifiedName:    i.verifiedName,
			Categories:      i.categories,
		})
	}
}

// handleResult
func (i *IqNode) handleResult(node *newxxmp.Node) {
	if node == nil {
		return
	}
	// children
	childNode := node.GetChildrenIndex(0)
	if childNode == nil {
		log.Println(i.GetChildrenIndex(0).GetTag(), "result ->", node.GetString())
		return
	}
	//fmt.Println("getTag--->", childNode.GetTag())
	switch childNode.GetTag() {
	case "list":
		fmt.Println("go to handleKeys")
		for _, n := range childNode.GetChildren() {
			if n.GetTag() == "user" {
				fmt.Println("handleKeys")
				i.handleKeys(n)
			}
		}
	case "group":
		i.handleGroup(childNode)
	case "invite":
		i.handleInvite(childNode)
	case "add":
		i.handleAddGroup(node)
	case "usync":
		i.handleUSync(childNode)
	case "picture":
		i.handlePicture(node)
	case "status":
		i.handleGetStatus(node)
	case "media_conn":
		i.handleMediaConn(node)
	case "qr":
		i.handleQr(node)
	case "verified_name":
		i.handleVerifiedName(node)
	case "response":
		i.handleResponse(node)
	default:

	}
}

func (i *IqNode) handleError(node *newxxmp.Node) {
	qrNode := node.GetChildrenByTag("error")
	code := qrNode.GetAttributeByValue("code")
	text := qrNode.GetAttributeByValue("text")
	i.errorEntity = entity.NewErrorEntity(code, text)
}

// 获取response数据
func (i *IqNode) handleResponse(node *newxxmp.Node) {
	responseNode := node.GetChildrenByTag("response")
	if responseNode != nil {
		categoriesNode := responseNode.GetChildrenByTag("categories")
		if categoriesNode != nil {
			listCategoriesNodes := categoriesNode.GetChildren()
			newList := make([]*entity.Category, 0)
			for i := 0; i < len(listCategoriesNodes); i++ {
				v := &entity.Category{
					Id:   listCategoriesNodes[i].GetAttributeByValue("id"),
					Name: string(listCategoriesNodes[i].GetData()),
				}
				newList = append(newList, v)
			}
			noTaBiz := responseNode.GetChildrenByTag("not_a_biz")
			bizCategoryNode := noTaBiz.GetChildrenByTag("category")
			id := bizCategoryNode.GetAttributeByValue("id")
			name := bizCategoryNode.GetData()
			i.categories = entity.NewCategories(newList, id, string(name))
		}
	}
}

// handlePicture
func (i *IqNode) handlePicture(node *newxxmp.Node) {
	from := node.GetAttributeByValue("from")
	pictureNode := node.GetChildrenByTag("picture")
	url := pictureNode.GetAttributeByValue("url")
	base64Str := ""
	data := pictureNode.Data
	if data != nil {
		base64Str = base64.StdEncoding.EncodeToString(pictureNode.GetData())
	}
	i.pictureInfo = entity.NewPictureInfo(from, url, base64Str)
}

// 状态需要回调
func (i *IqNode) handleGetStatus(node *newxxmp.Node) {
	statusNode := node.GetChildrenByTag("status")
	userNode := statusNode.GetChildrenByTag("user")
	jid := userNode.GetAttributeByValue("jid")
	t := userNode.GetAttributeByValue("t")
	signature := string(userNode.GetData())
	i.userStatus = entity.NewUserStatus(jid, signature, t)
}

// 获取cdn
func (i *IqNode) handleMediaConn(node *newxxmp.Node) {
	mediaConNode := node.GetChildrenByTag("media_conn")
	auth := mediaConNode.GetAttributeByValue("auth")
	hostname := mediaConNode.GetChildrenIndex(0).GetAttributeByValue("hostname")
	i.mediaConn = entity.NewMediaConn(hostname, auth)
}

// 获取二维码code
func (i *IqNode) handleQr(node *newxxmp.Node) {
	qrNode := node.GetChildrenByTag("qr")
	code := qrNode.GetAttributeByValue("code")
	jid := qrNode.GetAttributeByValue("jid")
	typeNode := qrNode.GetAttributeByValue("type")
	notify := qrNode.GetAttributeByValue("notify")
	i.qr = entity.NewQr(code, jid, typeNode, notify)
}

// 获取verified数据
func (i *IqNode) handleVerifiedName(node *newxxmp.Node) {
	verifieldNode := node.GetChildrenByTag("verified_name")
	if verifieldNode.Data != nil {
		ps := &waproto.VerifiedName{}
		err := proto.Unmarshal(verifieldNode.GetData(), ps)
		if err != nil {
			log.Println("获取verified数据出现异常", err.Error())
		}
		i.verifiedName = ps
	}
}

// handleUSync
func (i *IqNode) handleUSync(node *newxxmp.Node) {
	//uSyncNode := node.GetChildrenIndex(0)
	listNode := node.GetChildrenByTag("list")
	usyncContacts := entity.USyncContacts{}
	for _, userNode := range listNode.GetChildren() {
		var status, ctype, contact string
		jid := userNode.GetAttributeByValue("jid")
		// status
		statusNode := userNode.GetChildrenByTag("status")
		if statusNode != nil {
			if statusNode.GetAttributeByValue("type") == "" {
				status = string(statusNode.GetData())
			} else {
				status = "fail"
			}
		}
		// contact
		contactNode := userNode.GetChildrenByTag("contact")
		if contactNode != nil {
			ctype = contactNode.GetAttributeByValue("type")
			contact = contactNode.GetAttributeByValue("contact")
		}
		usyncContacts.AddContact(entity.NewUSyncInfo(jid, status, ctype, contact))
	}
	i.syncContacts = usyncContacts
}

// handleAddGroup
func (i *IqNode) handleAddGroup(node *newxxmp.Node) {
	from := node.GetAttributeByValue("from")
	// add node
	addNode := node.GetChildrenIndex(0)
	participants := make(map[string]entity.ParticipantAttr)
	for _, n := range addNode.GetChildren() {
		participant := make(entity.ParticipantAttr)
		jid := n.GetAttributeByValue("jid")
		err := n.GetAttributeByValue("error")
		if err != "" {
			participant["error"] = gvar.New(err)
		}
		participants[jid] = participant
	}
	i.addGroup = entity.NewAddGroup(from, participants)
}

// handleInvite
func (i *IqNode) handleInvite(node *newxxmp.Node) {
	i.inviteCode = node.GetAttributeByValue("code")
}

// handleGroup
func (i *IqNode) handleGroup(node *newxxmp.Node) {
	if node == nil {
		return
	}
	// id
	attrId := node.GetAttributeByValue("id")
	// creator
	attrCreator := node.GetAttributeByValue("creator")
	// creation
	attrCreation := node.GetAttributeByValue("creation")
	//subject
	attrSubject := node.GetAttributeByValue("subject")
	// s_t
	attrSt := node.GetAttributeByValue("s_t")
	// s_o
	attrSo := node.GetAttributeByValue("s_o")

	groupId := node.GetAttributeByValue("jid")
	// participants
	participants := make(map[string]entity.ParticipantAttr)
	for _, child := range node.GetChildren() {
		attrJid := child.GetAttributeByValue("jid")
		if attrJid != "" {
			attr := make(entity.ParticipantAttr)
			attrErr := child.GetAttributeByValue("err")
			if attrErr != "" {
				attr["error"] = gvar.New(attrErr)
			}
			attrType := child.GetAttributeByValue("type")
			if attrType != "" {
				attr["type"] = gvar.New(attrType, true)
			}
			phoneNumberType := child.GetAttributeByValue("phone_number")
			if phoneNumberType != "" {
				attr["phone_number"] = gvar.New(phoneNumberType, true)
			}
			participants[attrJid] = attr
		}
	}
	i.groupInfo = entity.NewGroupInfo(
		attrId,
		attrCreator,
		attrCreation,
		attrSubject,
		attrSt,
		attrSo,
		participants,
		groupId)
}

// handlerKeys iq -> []list -> user
func (i *IqNode) handleKeys(node *newxxmp.Node) {
	if node == nil {
		return
	}

	var regId, identity, key, sKey, sKeyId, keyId, signature []byte

	// jid
	jid := node.GetAttribute("jid").Value()
	for _, user := range node.GetChildren() {
		switch user.GetTag() {
		case "registration":
			regId = user.GetData()
			log.Println("registration:", hex.EncodeToString(regId))
		case "type":
			break
		case "identity":
			identity = user.GetData()
			log.Println("identity:", hex.EncodeToString(identity))
		case "skey":
			sKeyId = user.GetChildrenByTag("id").GetData()
			log.Println("sKeyId:", hex.EncodeToString(sKeyId))

			sKey = user.GetChildrenByTag("value").GetData()
			log.Println("sKey:", hex.EncodeToString(sKey))

			signature = user.GetChildrenByTag("signature").GetData()
			log.Println("signature:", hex.EncodeToString(signature))
		case "key":
			keyId = user.GetChildrenByTag("id").GetData()
			key = user.GetChildrenByTag("value").GetData()
			log.Println("key:", hex.EncodeToString(key))
		}

		//preKeys = append(preKeys,perKey)
	}

	preKey, err := entity.NewUserPreKeys(jid, regId, identity, key, sKey, sKeyId, keyId, signature)
	if err != nil {
		// TODO notify error promise 发送错误
		fmt.Println("NewUserPreKeys error ==> ", err)
		return
	}
	i.preKeys = append(i.preKeys, preKey)
	fmt.Println("preKey:", i.preKeys)
}

// Builder build node to ixxmp data
func (i *IqNode) Builder() ([]byte, error) {
	if len(i.d) > 0 {
		return i.d, nil
	}
	xxmpData := i.GetTokenArray().GetBytes(true)
	//log.Println("builder node ", i.Node.GetString())
	return xxmpData, nil
}

// createIqUserKeys 创建同步Keys
func crateIqUserKeys(users []string, id gtype.Int32, reason bool) *IqNode {
	//<iq id="02" xmlns="encrypt" type="get" to="@s.whatsapp.net">
	//	<key>
	//		<user S="8613266881211@s.whatsapp.net"/>
	//	</key>
	//</iq>

	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqAttributes := make([]newxxmp.Attribute, 4)
	iqAttributes[0] = newxxmp.NewAttribute("id", id.String())
	iqAttributes[1] = newxxmp.NewAttribute("xmlns", "encrypt")
	iqAttributes[2] = newxxmp.NewAttribute("type", "get")
	iqAttributes[3] = newxxmp.NewAttribute("to", "s.whatsapp.net")
	//uses
	usersNode := make([]*newxxmp.Node, 0)
	for _, user := range users {
		fmt.Println("send user:", user)
		userAttribute := make([]newxxmp.Attribute, 0)
		if !strings.Contains(user, "@s.whatsapp.net") {
			userAttribute = append(userAttribute, newxxmp.NewAttribute("jid", user+"@s.whatsapp.net"))
		} else {
			userAttribute = append(userAttribute, newxxmp.NewAttribute("jid", user))
		}

		if reason {
			userAttribute = append(userAttribute, newxxmp.NewAttribute("reason", "identity"))
		}

		usersNode = append(usersNode, &newxxmp.Node{Tag: "user", Attributes: userAttribute})
	}

	iqNode := &newxxmp.Node{
		Tag:        "iq",
		Attributes: iqAttributes,
		Children: []*newxxmp.Node{
			{
				Tag:      "key",
				Children: usersNode,
			},
		},
		Data: nil,
	}
	i.Node = iqNode
	log.Println("crateIqUserKeys create new node ", i.Node.GetString(), "id->", id)
	return i
}

// createIqConfig send urn:xmpp:whatsapp:push config
func createIqConfig(id gtype.Int32) *IqNode {
	/*
		<iq id='1' xmlns='urn:xmpp:whatsapp:push' type='get' to='s.whatsapp.net'>
			<config version='1'/>
		</iq>
	*/

	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}

	urn_xmpp_whatsapp_push := &newxxmp.Node{
		Tag: "iq",
		Attributes: []newxxmp.Attribute{
			newxxmp.NewAttribute("id", id.String()),
			newxxmp.NewAttribute("xmlns", "urn:xmpp:whatsapp:push"),
			newxxmp.NewAttribute("type", "get"),
			newxxmp.NewAttribute("to", "s.whatsapp.net"),
		},
		Children: []*newxxmp.Node{
			{
				Tag: "config",
				Attributes: []newxxmp.Attribute{
					newxxmp.NewAttribute("version", "1"),
				},
			},
		},
		Data: nil,
	}
	i.Node = urn_xmpp_whatsapp_push
	log.Println("crateIqUserKeys create new node ", i.Node.GetString(), "id->", id)
	return i
}

// createIqConfigOne
func createIqConfigOne(id gtype.Int32) *IqNode {
	/*
		<iq id='2' xmlns='w' type='get' to='s.whatsapp.net'>
			<props protocol='2' hash=''/>
		</iq>
	*/
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}

	urn_xmpp_whatsapp_push := &newxxmp.Node{
		Tag: "iq",
		Attributes: []newxxmp.Attribute{
			newxxmp.NewAttribute("id", id.String()),
			newxxmp.NewAttribute("xmlns", "w"),
			newxxmp.NewAttribute("type", "get"),
			newxxmp.NewAttribute("to", "s.whatsapp.net"),
		},
		Children: []*newxxmp.Node{
			{
				Tag: "props",
				Attributes: []newxxmp.Attribute{
					newxxmp.NewAttribute("protocol", "2"),
					newxxmp.NewAttribute("hash", ""),
				},
			},
		},
		Data: nil,
	}
	i.Node = urn_xmpp_whatsapp_push
	return i
}

// createOptoutlistIq
func createOptoutlistIq(id gtype.Int32) *IqNode {
	/*
			<iq id='2' xmlns='w' type='get' to='s.whatsapp.net'>
		<props protocol='2' hash=''/></iq>
	*/
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}

	urn_xmpp_whatsapp_push := &newxxmp.Node{
		Tag: "iq",
		Attributes: []newxxmp.Attribute{
			newxxmp.NewAttribute("id", id.String()),
			newxxmp.NewAttribute("xmlns", "optoutlist"),
			newxxmp.NewAttribute("type", "get"),
			newxxmp.NewAttribute("to", "s.whatsapp.net"),
		},
		Children: nil,
		Data:     nil,
	}
	i.Node = urn_xmpp_whatsapp_push
	return i
}

// createIqConfigTwo
func createIqConfigTwo(id gtype.Int32) *IqNode {
	/*
			<iq id='2' xmlns='w' type='get' to='s.whatsapp.net'>
		<props protocol='2' hash=''/></iq>
	*/
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}

	urn_xmpp_whatsapp_push := &newxxmp.Node{
		Tag: "iq",
		Attributes: []newxxmp.Attribute{
			newxxmp.NewAttribute("id", id.String()),
			newxxmp.NewAttribute("xmlns", "abt"),
			newxxmp.NewAttribute("type", "get"),
			newxxmp.NewAttribute("to", "s.whatsapp.net"),
		},
		Children: []*newxxmp.Node{
			{
				Tag: "props",
				Attributes: []newxxmp.Attribute{
					newxxmp.NewAttribute("protocol", "1"),
					newxxmp.NewAttribute("hash", ""),
				},
			},
		},
		Data: nil,
	}
	i.Node = urn_xmpp_whatsapp_push
	return i
}

// createIqActive
func createIqActive(id gtype.Int32) *IqNode {
	/*
		<iq id="2" xmlns="passive" type="set" to="@s.whatsapp.net">
		    <active/>
		</iq>
	*/
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "passive")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", "@s.whatsapp.net")
	// active node
	activeNode := newxxmp.EmptyNode("active")
	iqNode.Children.AddNode(activeNode)

	i.Node = iqNode
	return i
}

func createGetVerifiedName(id gtype.Int32, jid string) *IqNode {
	//<iq id='015' xmlns='w:biz' type='get'><verified_name jid='447466992083@s.whatsapp.net'/></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:biz")
	iqNode.Attributes.AddAttr("type", "get")
	verifiedNode := newxxmp.EmptyNode("verified_name")
	verifiedNode.Attributes.AddAttr("jid", jid)
	iqNode.Children.AddNode(verifiedNode)
	i.Node = iqNode
	return i
}

func createSendCategories(id gtype.Int32) *IqNode {
	//<iq to='s.whatsapp.net' type='get' id='0f' xmlns='fb:thrift_iq'><request type='catkit' op='typeahead' v='1'><query></query></request></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("to", "s.whatsapp.net")
	iqNode.Attributes.AddAttr("xmlns", "fb:thrift_iq")
	iqNode.Attributes.AddAttr("type", "get")
	requestNode := newxxmp.EmptyNode("request")
	requestNode.Attributes.AddAttr("type", "catkit")
	requestNode.Attributes.AddAttr("op", "typeahead")
	requestNode.Attributes.AddAttr("v", "1")
	requestNode.Children.AddNode(newxxmp.EmptyNode("query"))
	iqNode.Children.AddNode(requestNode)
	i.Node = iqNode
	return i
}

// createBusinessProfile
func createBusinessProfile(id gtype.Int32, categoryId string) *IqNode {
	//<iq id='011' xmlns='w:biz' type='set'><business_profile v='116'><categories><category id='1223524174334504'/></categories></business_profile></iq>
	//<iq id='010' xmlns='w:biz' type='set'><business_profile v='116' mutation_type='delta'><categories><category id='2250'/></categories></business_profile></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:biz")
	iqNode.Attributes.AddAttr("type", "set")
	requestNode := newxxmp.EmptyNode("business_profile")
	requestNode.Attributes.AddAttr("v", "1908")
	requestNode.Attributes.AddAttr("mutation_type", "delta")
	categoriesNode := newxxmp.EmptyNode("categories")
	categoryNode := newxxmp.EmptyNode("category")
	categoryNode.Attributes.AddAttr("id", categoryId)
	categoriesNode.Children.AddNode(categoryNode)
	requestNode.Children.AddNode(categoriesNode)
	iqNode.Children.AddNode(requestNode)
	i.Node = iqNode
	return i
}

// createBusinessProfileTow
func createBusinessProfileTow(id gtype.Int32, jid string) *IqNode {
	//<iq id='014' xmlns='w:biz' type='get'><business_profile v='116'><profile jid='6283166028332@s.whatsapp.net'/></business_profile></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:biz")
	iqNode.Attributes.AddAttr("type", "get")
	requestNode := newxxmp.EmptyNode("business_profile")
	requestNode.Attributes.AddAttr("v", "116")
	categoriesNode := newxxmp.EmptyNode("profile")
	categoriesNode.Attributes.AddAttr("jid", jid)
	requestNode.Children.AddNode(categoriesNode)
	iqNode.Children.AddNode(requestNode)
	i.Node = iqNode
	return i
}

// createIqPing
func createIqPing(id gtype.Int32) *IqNode {
	//<iq id="2" xmlns="w:p" type="get" to="@s.whatsapp.net">
	//    <ping/>
	//</iq>
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// node
	pingNode := &newxxmp.Node{
		Tag: NodeIq,
		Attributes: []newxxmp.Attribute{
			newxxmp.NewAttribute("id", id.String()),
			newxxmp.NewAttribute("xmlns", "w:p"),
			newxxmp.NewAttribute("type", "get"),
			newxxmp.NewAttribute("to", "s.whatsapp.net"),
		},
		Children: []*newxxmp.Node{
			{Tag: "ping"},
		},
	}
	i.Node = pingNode
	return i
}

// createPreKeys
func createPreKeys(key *record.PreKey) *newxxmp.Node {
	defer func() {
		if r := recover(); r != nil {
			//打印错误堆栈信息
			log.Printf("createPreKeys panic: %v\n", r)
		}
	}()
	// key node
	keyNode := newxxmp.EmptyNode("key")
	idNode := newxxmp.EmptyNode("id", utils.PutInt24(int(key.ID().Value)))
	bytes := key.KeyPair().PublicKey().Serialize()
	//log.Println("key:",hex.EncodeToString(bytes),key.KeyPair().PublicKey().Serialize()[1:32])
	valueNode := newxxmp.EmptyNode("value", bytes[1:])
	// set node
	keyNode.Children.AddNode(idNode)
	keyNode.Children.AddNode(valueNode)
	return keyNode
}

// createSignedPreKeys
func createSignedPreKeys(skey *record.SignedPreKey) *newxxmp.Node {
	defer func() {
		if r := recover(); r != nil {
			//打印错误堆栈信息
			log.Printf("createSignedPreKeys panic: %v\n", r)
		}
	}()
	sKeyNode := newxxmp.EmptyNode("skey")
	// id
	idNode := newxxmp.EmptyNode("id", utils.PutInt24(int(skey.ID())))
	sKeyNode.Children.AddNode(idNode)
	// value
	valueNode := newxxmp.EmptyNode("value", skey.KeyPair().PublicKey().Serialize()[1:])
	sKeyNode.Children.AddNode(valueNode)
	// value
	signatureNode := newxxmp.EmptyNode("signature", bytehelper.ArrayToSlice64(skey.Signature()))
	sKeyNode.Children.AddNode(signatureNode)

	return sKeyNode
}

// createIqPreKeyListNode
func createIqPreKeyListNode(preKeys []*record.PreKey) *newxxmp.Node {
	// list node
	listNode := newxxmp.EmptyNode("list")
	for _, key := range preKeys {
		// set node to key node
		listNode.Children.AddNode(createPreKeys(key))
	}
	return listNode
}

// createIqSetEncryptKeys 上传  identity keys
func createIqSetEncryptKeys(id gtype.Int32, preKeys []*record.PreKey, skey *record.SignedPreKey, identityKey identity.Key, regId uint32) *IqNode {
	/*
		<iq id="3" xmlns="encrypt" type="set" to="@s.whatsapp.net">
		    <identity>6b8289e7a3a6cda9ffb5a132c8a79f9ded99419034db058f7f87a04b48f1f811</identity>
		    <registration>fc0426936cd0</registration>
		    <type>fc0105</type>
		    <list>
		        <key>
		            <id>fc037a904f</id>
		            <value>fc207e36b51bd3a25c8b4cae6e975abacfa52c6fbb2c9e9b033fd9482b2853ae1922</value>
		        </key>
		    </list>
		    <skey>
		        <id>fc03000000</id>
		        <value>fc2048266d76f392ff7469316c7c6fce603fb6424825ea8762e0f8ac7276f3f36a0e</value>
		        <signature>fc40bf0fe96dae238036c140eb9d68b8a05814bad89ddc65373e33c9d87d5efdb681cff2e3c6fbd1588b1750669f2338312afb82e82c0e0029795f05b20efa33290d</signature>
		    </skey>
		</iq>
	*/
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "encrypt")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", "@s.whatsapp.net")
	// identity node
	identityNode := newxxmp.EmptyNode("identity")
	identityNode.SetData(identityKey.PublicKey().Serialize()[1:])
	// set identity node to iq node
	iqNode.Children.AddNode(identityNode)
	// registration node
	registrationNode := newxxmp.EmptyNode("registration")
	// uint32 to bytes
	regIdData := make([]byte, 4)
	binary.BigEndian.PutUint32(regIdData, regId)
	registrationNode.SetData(regIdData)
	// set registration node to iq node
	iqNode.Children.AddNode(registrationNode)
	// type node
	typeNode := newxxmp.EmptyNode("type", []byte{0x05})
	iqNode.Children.AddNode(typeNode)
	// set key list node
	iqNode.Children.AddNode(createIqPreKeyListNode(preKeys))
	// set skey node
	iqNode.Children.AddNode(createSignedPreKeys(skey))

	i.Node = iqNode
	return i
}

// createIqUSync 同步联系人
func createIqUSync(id gtype.Int32, contacts []string) *IqNode {
	/*
			扫码同步
			<iq
		    xmlns='usync' id='0f' type='get'>
		    <usync sid='sync_sid_delta_9c4d2691-119f-46b1-a54c-edbe427d798e' index='0' last='true' mode='delta' context='interactive'>
		        <query>
		            <contact/>
		            <status/>
		            <business>
		                <verified_name/>
		                <profile v='116'/>
		            </business>
		            <devices version='2'/>
		        </query>
		        <list>
		        </list>
		    </usync>
		</iq>
	*/
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// new empty node
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("xmlns", "usync")
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("type", "get")
	// usync node
	usyncNode := newxxmp.EmptyNode("usync")
	usyncNode.Attributes.AddAttr("sid", "sync_sid_delta_"+guuid.New().String())
	usyncNode.Attributes.AddAttr("index", "0")
	usyncNode.Attributes.AddAttr("last", "true")
	usyncNode.Attributes.AddAttr("mode", "delta")
	usyncNode.Attributes.AddAttr("context", "interactive")
	// query node
	queryNode := newxxmp.EmptyNode("query")
	queryNode.Children.AddNode(newxxmp.EmptyNode("contact"))
	queryNode.Children.AddNode(newxxmp.EmptyNode("status"))
	// business node
	/*businessNode := newxxmp.EmptyNode("business")
	businessNode.Children.AddNode(newxxmp.EmptyNode("verified_name"))
	businessNode.Children.AddNode(newxxmp.EmptyNode("profile", newxxmp.NewAttribute("v", "116")))
	// set business node to  query node
	queryNode.Children.AddNode(businessNode)*/
	// set devices version=2
	devicesNode := newxxmp.EmptyNode("devices")
	devicesNode.Attributes.AddAttr("version", "2")
	queryNode.Children.AddNode(devicesNode)
	// set query node to usync node
	usyncNode.Children.AddNode(queryNode)
	// list node
	listNode := newxxmp.EmptyNode("list")
	for _, contact := range contacts {
		userNode := newxxmp.EmptyNode("user")
		contactNode := newxxmp.EmptyNode("contact")
		if strings.Index(contact, "+") == -1 {
			contact = "+" + contact
		}
		fmt.Println(contact)
		contactNode.SetData([]byte(contact))
		userNode.Children.AddNode(contactNode)
		listNode.Children.AddNode(userNode)
	}
	usyncNode.Children.AddNode(listNode)
	iqNode.Children.AddNode(usyncNode)
	i.Node = iqNode
	return i
}

// createIqUSyncAdd 扫码后第一次同步
func createIqUSyncAdd(id gtype.Int32, contacts []string) *IqNode {
	/*<iq
	    xmlns='usync' id='01e' type='get'>
	    <usync sid='sync_sid_query_0ad2cd71-180b-4f16-8560-503bfc6e1419' index='0' last='true' mode='query' context='add'>
	        <query>
	            <contact/>
	            <status/>
	            <business>
	                <verified_name/>
	                <profile v='116'/>
	            </business>
	            <picture type='preview'/>
	        </query>
	        <list>
	            <user jid='19048786157@s.whatsapp.net'></user>
	        </list>
	    </usync>
	</iq>*/
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// new empty node
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("xmlns", "usync")
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("type", "get")
	// usync node
	usyncNode := newxxmp.EmptyNode("usync")
	usyncNode.Attributes.AddAttr("sid", "sync_sid_query_"+guuid.New().String())
	usyncNode.Attributes.AddAttr("index", "0")
	usyncNode.Attributes.AddAttr("last", "true")
	usyncNode.Attributes.AddAttr("mode", "query")
	usyncNode.Attributes.AddAttr("context", "add")
	// query node
	queryNode := newxxmp.EmptyNode("query")
	queryNode.Children.AddNode(newxxmp.EmptyNode("contact"))
	queryNode.Children.AddNode(newxxmp.EmptyNode("status"))
	// business node
	businessNode := newxxmp.EmptyNode("business")
	businessNode.Children.AddNode(newxxmp.EmptyNode("verified_name"))
	businessNode.Children.AddNode(newxxmp.EmptyNode("profile", newxxmp.NewAttribute("v", "116")))
	// set business node to  query node
	queryNode.Children.AddNode(businessNode)
	pictureNode := newxxmp.EmptyNode("picture")
	pictureNode.Attributes.AddAttr("type", "preview")
	queryNode.Children.AddNode(pictureNode)
	// set query node to usync node
	usyncNode.Children.AddNode(queryNode)
	// list node
	listNode := newxxmp.EmptyNode("list")
	for _, contact := range contacts {
		userNode := newxxmp.EmptyNode("user")
		userNode.Attributes.AddAttr("jid", NewJid(contact).Jid())
		listNode.Children.AddNode(userNode)
	}
	usyncNode.Children.AddNode(listNode)
	iqNode.Children.AddNode(usyncNode)
	i.Node = iqNode
	return i
}

// createIqUSyncInteractive -扫码后第二次同步
func createIqUSyncInteractive(id gtype.Int32, contacts []string) *IqNode {
	/*<iq
	    xmlns='usync' id='01f' type='get'>
	    <usync sid='sync_sid_delta_82ee3aff-81f0-41be-b65d-1566b9d118de' index='0' last='true' mode='delta' context='interactive'>
	        <query>
	            <contact/>
	            <status/>
	            <business>
	                <verified_name/>
	                <profile v='116'/>
	            </business>
	            <devices version='2'/>
	        </query>
	        <list>
	            <user>
	                <contact>+19048786157</contact>
	            </user>
	        </list>
	    </usync>
	</iq>*/
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// new empty node
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("xmlns", "usync")
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("type", "get")
	// usync node
	usyncNode := newxxmp.EmptyNode("usync")
	usyncNode.Attributes.AddAttr("sid", "sync_sid_delta_"+guuid.New().String())
	usyncNode.Attributes.AddAttr("index", "0")
	usyncNode.Attributes.AddAttr("last", "true")
	usyncNode.Attributes.AddAttr("mode", "delta")
	usyncNode.Attributes.AddAttr("context", "interactive")
	// query node
	queryNode := newxxmp.EmptyNode("query")
	queryNode.Children.AddNode(newxxmp.EmptyNode("contact"))
	queryNode.Children.AddNode(newxxmp.EmptyNode("status"))
	// business node
	businessNode := newxxmp.EmptyNode("business")
	businessNode.Children.AddNode(newxxmp.EmptyNode("verified_name"))
	businessNode.Children.AddNode(newxxmp.EmptyNode("profile", newxxmp.NewAttribute("v", "116")))
	// set business node to  query node
	queryNode.Children.AddNode(businessNode)
	pictureNode := newxxmp.EmptyNode("devices")
	pictureNode.Attributes.AddAttr("version", "2")
	queryNode.Children.AddNode(pictureNode)
	// set query node to usync node
	usyncNode.Children.AddNode(queryNode)
	// list node
	listNode := newxxmp.EmptyNode("list")
	for _, contact := range contacts {
		userNode := newxxmp.EmptyNode("user")
		contactNode := newxxmp.EmptyNode("contact")
		phone := "+" + strings.ReplaceAll(contact, "@s.whatsapp.net", "")
		contactNode.SetData([]byte(phone))
		userNode.Children.AddNode(contactNode)
		listNode.Children.AddNode(userNode)
	}
	usyncNode.Children.AddNode(listNode)
	iqNode.Children.AddNode(usyncNode)
	i.Node = iqNode
	return i
}

// createIqUSyncSyncAddOneContacts  添加单个联系人
func createIqUSyncSyncAddOneContacts(id gtype.Int32, contacts []string) *IqNode {
	/*
			<iq
		    xmlns='usync' id='05' type='get'>
		    <usync sid='sync_sid_delta_f267ee49-d9ee-42c7-95c6-d39bb351a5a9' index='0' last='true' mode='delta' context='interactive'>
		        <query>
		            <contact/>
		            <status/>
		            <business>
		                <verified_name/>
		                <profile v='116'/>
		            </business>
		            <devices version='2'/>
		        </query>
		        <list>
		            <user>
		                <contact>+16815159081</contact>
		            </user>
		        </list>
		    </usync>
		</iq>
	*/
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// new empty node
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("xmlns", "usync")
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("type", "get")
	// usync node
	usyncNode := newxxmp.EmptyNode("usync")
	usyncNode.Attributes.AddAttr("sid", "sync_sid_delta_"+guuid.New().String())
	usyncNode.Attributes.AddAttr("index", "0")
	usyncNode.Attributes.AddAttr("last", "true")
	usyncNode.Attributes.AddAttr("mode", "delta")
	usyncNode.Attributes.AddAttr("context", "interactive")
	// query node
	queryNode := newxxmp.EmptyNode("query")
	queryNode.Children.AddNode(newxxmp.EmptyNode("contact"))
	queryNode.Children.AddNode(newxxmp.EmptyNode("status"))
	// business node
	businessNode := newxxmp.EmptyNode("business")
	businessNode.Children.AddNode(newxxmp.EmptyNode("verified_name"))
	businessNode.Children.AddNode(newxxmp.EmptyNode("profile", newxxmp.NewAttribute("v", "116")))
	// set business node to  query node
	queryNode.Children.AddNode(businessNode)
	pictureNode := newxxmp.EmptyNode("devices")
	pictureNode.Attributes.AddAttr("version", "2")
	queryNode.Children.AddNode(pictureNode)
	// set query node to usync node
	usyncNode.Children.AddNode(queryNode)
	// list node
	listNode := newxxmp.EmptyNode("list")
	for _, contact := range contacts {
		userNode := newxxmp.EmptyNode("user")
		contactNode := newxxmp.EmptyNode("contact")
		phone := "+" + strings.ReplaceAll(contact, "@s.whatsapp.net", "")
		contactNode.SetData([]byte(phone))
		userNode.Children.AddNode(contactNode)
		listNode.Children.AddNode(userNode)
	}
	usyncNode.Children.AddNode(listNode)
	iqNode.Children.AddNode(usyncNode)
	i.Node = iqNode
	return i
}

// createIqContactUSyncSyncAddOneContacts  添加单个联系人
func createIqContactUSyncSyncAddOneContacts(id gtype.Int32, contacts []string) *IqNode {
	/*
		<iq xmlns='usync' id='0d' type='get'>
		<usync sid='ContactSyncHelpersync_sid_upload_6241251a-9267-4fcb-8571-fe18b3c2c098' index='0' last='true' mode='delta' context='background' allow_mutation='true'>
		<query>
		<contact metadata_version='1'/>
		</query>
		<list>
		<user jid='15044389256@s.whatsapp.net'>
		<contact>
		+15044389256
		</contact>
		<contact_metadata>
		CgwipXc4tHzWlXpBm68QARo23povQMORE4bRag2QhqE5gu1LBaTZf8SDtSmfy1mbNgE5zLCJ3vqSVULtdog7un5qlkaLd/fO
		</contact_metadata>
		</user>
		</list>
		</usync>
		</iq>
	*/
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// new empty node
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("xmlns", "usync")
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("type", "get")
	// usync node
	usyncNode := newxxmp.EmptyNode("usync")
	usyncNode.Attributes.AddAttr("sid", "ContactSyncHelpersync_sid_upload_"+guuid.New().String())
	usyncNode.Attributes.AddAttr("index", "0")
	usyncNode.Attributes.AddAttr("last", "true")
	usyncNode.Attributes.AddAttr("mode", "delta")
	usyncNode.Attributes.AddAttr("context", "background")
	usyncNode.Attributes.AddAttr("allow_mutation", "true")
	// query node
	queryNode := newxxmp.EmptyNode("query")
	queryContactNode := newxxmp.EmptyNode("contact")
	queryContactNode.Attributes.AddAttr("metadata_version", "1")
	queryNode.Children.AddNode(queryContactNode)
	// set query node to usync node
	usyncNode.Children.AddNode(queryNode)

	// list node
	listNode := newxxmp.EmptyNode("list")
	for _, contact := range contacts {
		userNode := newxxmp.EmptyNode("user")
		userNode.Attributes.AddAttr("jid", (&JId{S: strings.ReplaceAll(contact, "+", "")}).Jid())
		contactNode := newxxmp.EmptyNode("contact")
		phone := "+" + strings.ReplaceAll(contact, "@s.whatsapp.net", "")
		contactNode.SetData([]byte(phone))
		userNode.Children.AddNode(contactNode)
		listNode.Children.AddNode(userNode)
	}
	usyncNode.Children.AddNode(listNode)
	iqNode.Children.AddNode(usyncNode)
	i.Node = iqNode
	return i
}

// createIqUSyncSyncAddScanContacts
func createIqUSyncSyncAddScanContacts(id gtype.Int32, contacts []string) *IqNode {
	//<iq xmlns='usync' id='07' type='get'>
	//	<usync sid='sync_sid_query_d684e03c-5ed6-4489-8bff-1e20d0676059' index='0' last='true' mode='query' context='interactive'>
	//			<query><contact/><status/><business><verified_name/><profile v='116'/></business><picture type='preview'/></query>
	//			<list><user><contact>+19342074269</contact></user></list>
	//  </usync>
	//</iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// new empty node
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("xmlns", "usync")
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("type", "get")
	// usync node
	usyncNode := newxxmp.EmptyNode("usync")
	usyncNode.Attributes.AddAttr("sid", "sync_sid_delta_"+guuid.New().String())
	usyncNode.Attributes.AddAttr("index", "0")
	usyncNode.Attributes.AddAttr("last", "true")
	usyncNode.Attributes.AddAttr("mode", "query")
	usyncNode.Attributes.AddAttr("context", "interactive")
	// query node
	queryNode := newxxmp.EmptyNode("query")
	queryNode.Children.AddNode(newxxmp.EmptyNode("contact"))
	queryNode.Children.AddNode(newxxmp.EmptyNode("status"))
	// business node
	businessNode := newxxmp.EmptyNode("business")
	businessNode.Children.AddNode(newxxmp.EmptyNode("verified_name"))
	businessNode.Children.AddNode(newxxmp.EmptyNode("profile", newxxmp.NewAttribute("v", "116")))
	// set business node to  query node
	queryNode.Children.AddNode(businessNode)
	pictureNode := newxxmp.EmptyNode("picture")
	pictureNode.Attributes.AddAttr("type", "preview")
	queryNode.Children.AddNode(pictureNode)
	// set query node to usync node
	usyncNode.Children.AddNode(queryNode)
	// list node
	listNode := newxxmp.EmptyNode("list")
	for _, contact := range contacts {
		userNode := newxxmp.EmptyNode("user")
		contactNode := newxxmp.EmptyNode("contact")
		phone := "+" + strings.ReplaceAll(contact, "@s.whatsapp.net", "")
		contactNode.SetData([]byte(phone))
		userNode.Children.AddNode(contactNode)
		listNode.Children.AddNode(userNode)
	}
	usyncNode.Children.AddNode(listNode)
	iqNode.Children.AddNode(usyncNode)
	i.Node = iqNode
	return i
}

// createIqAddGroup 邀请成员
func createIqAddGroup(id gtype.Int32, to string, participants ...string) *IqNode {
	/*
		<iq id="7" xmlns="w:g2" type="set" to="6283827948009-1618231574@g.us">
		    <add>
		        <participant jid="886933638868@s.whatsapp.net"/>
		    </add>
		</iq>
	*/

	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", (&JId{S: to}).GroupId())
	// add node
	addNode := newxxmp.EmptyNode("add")
	for _, participant := range participants {
		participantNode := newxxmp.EmptyNode("participant")
		participantNode.Attributes.AddAttr("jid", (&JId{S: participant}).Jid())
		addNode.Children.AddNode(participantNode)
	}
	iqNode.Children.AddNode(addNode)
	i.Node = iqNode
	return i
}

// createIqInvite 获取&请邀请链接
func createIqInvite(id gtype.Int32, to, code string) *IqNode {
	/*
		<iq id="02" xmlns="w:g2" type="get" to="6283827948009-1618227309@g.us">
		    <invite/>
		</iq>
	*/
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("to", to)
	inviteNode := newxxmp.EmptyNode("invite")
	if code != "" {
		//iq id='04' xmlns='w:g2' type='set' to='g.us'><invite code='IAlVfXsZJW13nKtyieWNQ3'/></iq>
		iqNode.Attributes.AddAttr("type", "set")
		inviteNode.Attributes.AddAttr("code", code)
	} else {
		iqNode.Attributes.AddAttr("type", "get")
	}
	// set invite node to iq node
	iqNode.Children.AddNode(inviteNode)
	i.Node = iqNode
	return i
}

// createIqWg2Query 获取群成员
func createIqWg2Query(id gtype.Int32, groupId string) *IqNode {
	/*
		<iq id="3" xmlns="w:g2" type="get" to="6283827948009-1617871241@g.us">
		    <query request="interactive"/>
		</iq>
	*/
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("type", "get")
	iqNode.Attributes.AddAttr("to", groupId)
	// query node
	queryNode := newxxmp.EmptyNode("query")
	queryNode.Attributes.AddAttr("request", "interactive")
	// set query node
	iqNode.Children.AddNode(queryNode)
	i.Node = iqNode
	return i
}

// createIqGetGroupCode 获取二维码
func createIqGetGroupCode(id gtype.Int32, groupId string) *IqNode {
	//<iq id='06' xmlns='w:g2' type='get' to='85366311809-1623558808@g.us'><invite/></iq>
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("type", "get")
	iqNode.Attributes.AddAttr("to", groupId)
	invite := newxxmp.EmptyNode("invite")
	iqNode.Children.AddNode(invite)
	i.Node = iqNode
	return i
}

// 设置群管理
func createIqSetGroupAdmin(id gtype.Int32, groupId, toWid string) *IqNode {
	//<iq id='6' xmlns='w:g2' type='set' to='85366311809-1623558808@g.us'>
	//	<promote><participant jid='8613266881211@s.whatsapp.net'/></promote>
	//</iq>
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", groupId)
	promoteNode := newxxmp.EmptyNode("promote")
	participantNode := newxxmp.EmptyNode("participant")
	participantNode.Attributes.AddAttr("jid", toWid)
	promoteNode.Children.AddNode(participantNode)
	iqNode.Children.AddNode(promoteNode)
	i.Node = iqNode
	return i
}

// 封锁用户
func createIqUpateBlock(id gtype.Int32, toWid string, block bool) *IqNode {
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	var statblock string
	if block {
		statblock = "block"
	} else {
		statblock = "unblock"
	}
	// node
	Block := &newxxmp.Node{
		Tag: NodeIq,
		Attributes: []newxxmp.Attribute{
			newxxmp.NewAttribute("id", id.String()),
			newxxmp.NewAttribute("xmlns", "blocklist"),
			newxxmp.NewAttribute("type", "set"),
			newxxmp.NewAttribute("to", "s.whatsapp.net"),
		},
		Children: []*newxxmp.Node{
			{
				Tag: "item",
				Attributes: []newxxmp.Attribute{
					newxxmp.NewAttribute("action", statblock),
					newxxmp.NewAttribute("jid", toWid),
				},
			},
		},
	}
	i.Node = Block
	return i
}

// createBuildEncryptNode 发消息会用到
func createBuildEncryptNode(id gtype.Int32, u string) *IqNode {
	//<iq id='03' xmlns='encrypt' type='get' to='s.whatsapp.net'><key><user jid='601164346429.0:0@s.whatsapp.net'/></key></iq>
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "encrypt")
	iqNode.Attributes.AddAttr("type", "get")
	iqNode.Attributes.AddAttr("to", "s.whatsapp.net")
	// active node
	keyNode := newxxmp.EmptyNode("key")
	userNode := newxxmp.EmptyNode("user")
	jid := strings.ReplaceAll(u, "@s.whatsapp.net", ".0:0@s.whatsapp.net")
	userNode.Attributes.AddAttr("jid", jid)
	keyNode.Children.AddNode(userNode)
	iqNode.Children.AddNode(keyNode)
	i.Node = iqNode
	return i
}

// 取消群管理
func createIqDemoteGroupAdmin(id gtype.Int32, groupId, toWid string) *IqNode {
	//<iq id='5' xmlns='w:g2' type='set' to='85366311809-1623558808@g.us'>
	//	<demote><participant jid='8613266881211@s.whatsapp.net'/></demote>
	//	</iq>
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", groupId)
	promoteNode := newxxmp.EmptyNode("demote")
	participantNode := newxxmp.EmptyNode("participant")
	participantNode.Attributes.AddAttr("jid", toWid)
	promoteNode.Children.AddNode(participantNode)
	iqNode.Children.AddNode(promoteNode)
	i.Node = iqNode
	return i
}

// 退出群组
func createIqLeaveGroup(id gtype.Int32, groupId string) *IqNode {
	//<iq id='5' xmlns='w:g2' type='set' to='g.us'><leave><group id='85366311809-1623558808@g.us'/></leave></iq>
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", "g.us")
	leaveNode := newxxmp.EmptyNode("leave")
	groupNode := newxxmp.EmptyNode("group")
	groupNode.Attributes.AddAttr("id", groupId)
	leaveNode.Children.AddNode(groupNode)
	iqNode.Children.AddNode(leaveNode)
	i.Node = iqNode
	return i
}

// createPresencesSubscribeNew
func createPresencesSubscribeNew(id gtype.Int32, u string) *PresenceNode {
	//<presence type="subscribe" to="xxxxx@s.whatsapp.net"/>
	p := &PresenceNode{id: u, BaseNode: NewBaseNode()}
	// create node
	n := &newxxmp.Node{
		Tag: NodePresence,
		Attributes: []newxxmp.Attribute{
			newxxmp.NewAttribute("type", "subscribe"),
			newxxmp.NewAttribute("to", u),
		},
	}
	p.Node = n
	return p
}

// createIqGroupDesc 设置群组描述
func createIqGroupDesc(id gtype.Int32, groupId string, desc string) *IqNode {
	//<iq id='06' xmlns='w:g2' type='set' to='85366311809-1624079613@g.us'>
	//<description id='2D012316694A0684A4C75588F8B7C8F0'><body>1111111111\U0001f600</body></description></iq>
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", groupId)
	descriptionNode := newxxmp.EmptyNode("description")
	descriptionNode.Attributes.AddAttr("id", "")
	//descriptionNode
	bodyNode := newxxmp.EmptyNode("body")
	bodyNode.SetData([]byte(desc))
	descriptionNode.Children.AddNode(bodyNode)
	iqNode.Children.AddNode(descriptionNode)
	i.Node = iqNode
	return i
}

// 设置群名称
func createIqSetGroupName(id gtype.Int32, to, Name string) *IqNode {
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("to", to)
	iqNode.Attributes.AddAttr("type", "set")
	queryNode := newxxmp.EmptyNode("subject")
	queryNode.SetData([]byte(Name))
	iqNode.Children.AddNode(queryNode)
	i.Node = iqNode
	return i
}

// 更改组是否被锁定（即是否只有管理员可以修改组信息）。
func createIqSetGroupLocked(id gtype.Int32, to string, locked bool) *IqNode {
	tag := "locked"
	if !locked {
		tag = "unlocked"
	}
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("to", to)
	iqNode.Attributes.AddAttr("type", "set")
	queryNode := newxxmp.EmptyNode(tag)
	iqNode.Children.AddNode(queryNode)
	i.Node = iqNode
	return i
}

// 更改组是否处于公告模式（即是否只有管理员可以发送消息）
func createIqSetGroupAnnounce(id gtype.Int32, to string, announce bool) *IqNode {
	tag := "announcement"
	if !announce {
		tag = "not_announcement"
	}
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("to", to)
	iqNode.Attributes.AddAttr("type", "set")
	queryNode := newxxmp.EmptyNode(tag)
	iqNode.Children.AddNode(queryNode)
	i.Node = iqNode
	return i
}

// 修改群组头像
func createIqSetGroupPhoto(id gtype.Int32, pictureData []byte, to string) *IqNode {
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:profile:picture")
	iqNode.Attributes.AddAttr("to", to)
	iqNode.Attributes.AddAttr("type", "set")
	// picture node
	pictureNode := newxxmp.EmptyNode("picture")
	pictureNode.Attributes.AddAttr("type", "image")
	pictureNode.SetData(pictureData)
	// set picture node to iq node
	iqNode.Children.AddNode(pictureNode)

	i.Node = iqNode
	return i
}

// createIqGroup 创建群聊
func createIqGroup(id gtype.Int32, u, subject string, participants []string) *IqNode {
	/*
		<iq xmlns="w:g2" id="01" type="set" to="@g.us">
		    <create subject="Hu" key="6283827948009-bc310b899631417283e97452f1076ec6@temp">
		        <participant S="886926932491@s.whatsapp.net"/>
		        <participant S="886955754531@s.whatsapp.net"/>
		        <participant S="84878185730@s.whatsapp.net"/>
		    </create>
		</iq>
	*/
	// default promise 超时100秒

	/*<create key="ED19EB9FCCBCC923" subject="这是名字">
		<participant jid="60192424629@s.whatsapp.net"/>
		<participant jid="60193511256@s.whatsapp.net"/>
		<participant jid="60192571526@s.whatsapp.net"/>
	</create>*/

	/*<group addressing_mode="pn" creation="1695404984" creator="996558350408@s.whatsapp.net" id="120363159405473766" s_o="9965583
	50408@s.whatsapp.net" s_t="1695404984" subject="这是名字"><member_add_mode>admin_add</member_add_mode><participant jid="9965
	58350408@s.whatsapp.net" type="superadmin"/><participant error="403" jid="60193511256@s.whatsapp.net"><add_request code="obN
	muEGuuER043kt" expiration="1695664184"/></participant><participant error="403" jid="60192571526@s.whatsapp.net"><add_request
	 code="UQq8iugYVxlF3n6h" expiration="1695664184"/></participant><participant error="403" jid="60192424629@s.whatsapp.net"><add_request code="f+1XTsXCplI4RboE" expiration="1695664184"/></participant></group>*/

	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	key := fmt.Sprintf("%s-%s@temp", u, strings.ReplaceAll(guuid.New().String(), "-", ""))
	// participants
	participantsNode := make([]*newxxmp.Node, 0)
	for _, participant := range participants {
		if !strings.Contains(participant, "@s.whatsapp.net") {
			participant = participant + "@s.whatsapp.net"
		}
		// create participants node
		pNode := &newxxmp.Node{
			Tag: "participant",
			Attributes: []newxxmp.Attribute{
				newxxmp.NewAttribute("jid", participant),
			},
		}
		participantsNode = append(participantsNode, pNode)
	}
	// create iq
	n := &newxxmp.Node{
		Tag: NodeIq,
		Attributes: []newxxmp.Attribute{
			newxxmp.NewAttribute("xmlns", "w:g2"),
			newxxmp.NewAttribute("id", id.String()),
			newxxmp.NewAttribute("type", "set"),
			newxxmp.NewAttribute("to", "@g.us"),
		},
		Children: []*newxxmp.Node{
			{
				Tag: "create",
				Attributes: []newxxmp.Attribute{
					newxxmp.NewAttribute("subject", subject),
					newxxmp.NewAttribute("key", key),
				},
				Children: participantsNode,
			},
		},
	}
	i.Node = n
	return i
}

// createIqGroupMember 获取群成员
func createIqGroupMember(id gtype.Int32, u string) *IqNode {
	//<iq id='2' xmlns='w:g2' type='get' to='919999904379-1624957782@g.us'><query request='interactive'/></iq>
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:g2")
	iqNode.Attributes.AddAttr("to", u)
	iqNode.Attributes.AddAttr("type", "get")
	queryNode := newxxmp.EmptyNode("query")
	queryNode.Attributes.AddAttr("request", "interactive")
	iqNode.Children.AddNode(queryNode)
	i.Node = iqNode
	return i
}

// createIqSetProfilePicture 设置用户头像
func createIqSetProfilePicture(id gtype.Int32, pictureData []byte, to string) *IqNode {
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:profile:picture")
	iqNode.Attributes.AddAttr("to", to)
	iqNode.Attributes.AddAttr("type", "set")
	// picture node
	pictureNode := newxxmp.EmptyNode("picture")
	pictureNode.Attributes.AddAttr("type", "image")
	pictureNode.SetData(pictureData)
	// set picture node to iq node
	iqNode.Children.AddNode(pictureNode)

	i.Node = iqNode
	return i
}

// 获取cdn
func createIqMediaCon(id gtype.Int32) *IqNode {
	// default promise 超时100秒
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:m")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", "s.whatsapp.net")
	mediaNode := newxxmp.EmptyNode("media_conn")
	iqNode.Children.AddNode(mediaNode)
	i.Node = iqNode
	return i
}

// createIqGetQr 获取二维码
func createIqGetQr(id gtype.Int32) *IqNode {
	//<iq id='02' xmlns='w:qr' type='set'><qr type='contact' action='get'/></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:qr")
	iqNode.Attributes.AddAttr("type", "set")
	qr := newxxmp.EmptyNode("qr")
	qr.Attributes.AddAttr("type", "contact")
	qr.Attributes.AddAttr("action", "get")
	iqNode.Children.AddNode(qr)
	i.Node = iqNode
	return i
}

// createIqRevokeQr 重置二维码
func createIqRevokeQr(id gtype.Int32) *IqNode {
	//<iq id='05' xmlns='w:qr' type='set'><qr type='contact' action='revoke'/></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:qr")
	iqNode.Attributes.AddAttr("type", "set")
	qr := newxxmp.EmptyNode("qr")
	qr.Attributes.AddAttr("type", "contact")
	qr.Attributes.AddAttr("action", "revoke")
	iqNode.Children.AddNode(qr)
	i.Node = iqNode
	return i
}

// createIqScanCode 扫码二维码
func createIqScanCode(id gtype.Int32, code string, opCode int32) *IqNode {
	//<iq id='03' xmlns='w:qr' type='get'><qr code='3OLFTKU2ZTIYN1'/></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	if opCode == 0 {
		// iq node
		iqNode := newxxmp.EmptyNode(NodeIq)
		iqNode.Attributes.AddAttr("id", id.String())
		iqNode.Attributes.AddAttr("xmlns", "w:qr")
		iqNode.Attributes.AddAttr("type", "get")
		qr := newxxmp.EmptyNode("qr")
		qr.Attributes.AddAttr("code", code)
		iqNode.Children.AddNode(qr)
		i.Node = iqNode
		return i
	} else {
		//<iq id='02' xmlns='w:g2' type='get' to='g.us'><invite code='IAlVfXsZJW13nKtyieWNQ3'/></iq>
		iqNode := newxxmp.EmptyNode(NodeIq)
		iqNode.Attributes.AddAttr("id", id.String())
		iqNode.Attributes.AddAttr("xmlns", "w:g2")
		iqNode.Attributes.AddAttr("type", "get")
		iqNode.Attributes.AddAttr("to", "g.us")
		inviteNode := newxxmp.EmptyNode("invite")
		inviteNode.Attributes.AddAttr("code", code)
		iqNode.Children.AddNode(inviteNode)
		i.Node = iqNode
		return i
	}
}

// createIqNickName
func createIqNickName(id gtype.Int32, name string) *IqNode {
	//<presence type='available' name='000'/>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	presenceNode := newxxmp.EmptyNode("presence")
	presenceNode.Attributes.AddAttr("type", "available")
	presenceNode.Attributes.AddAttr("name", name)
	i.Node = presenceNode
	return i
}

// createIqGetPicture 获取头像
func createIqGetPicture(id gtype.Int32, u string) *IqNode {
	/*
			<iq id="02" xmlns="w:profile:picture" to="886933638868@s.whatsapp.net" type="get">
		    	<picture query="url" type="image"/>
			</iq>

			result
			<iq from="886933638868@s.whatsapp.net" type="result" id="02">
		   	 	<picture id="1445084059" type="image" url="https://pps.whatsapp.net/v/t61.24694-24/55964022_277198593191373_3871628458580770816_n.jpg?ccb=11-4&oh=1e13b946655722e0111f419988ebed93&oe=608CA872" direct_path="/v/t61.24694-24/55964022_277198593191373_3871628458580770816_n.jpg?ccb=11-4&oh=1e13b946655722e0111f419988ebed93&oe=608CA872"/>
			</iq>
	*/

	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:profile:picture")
	iqNode.Attributes.AddAttr("to", "s.whatsapp.net")
	iqNode.Attributes.AddAttr("type", "get")
	iqNode.Attributes.AddAttr("target", u)

	pictureNode := newxxmp.EmptyNode("picture")
	pictureNode.Attributes.AddAttr("query", "url")
	pictureNode.Attributes.AddAttr("type", "image")
	// set picture node to iq node
	iqNode.Children.AddNode(pictureNode)

	i.Node = iqNode
	return i
}

// createIqGetPreview 获取头像
func createIqGetPreview(id gtype.Int32, u string) *IqNode {
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "w:profile:picture")
	iqNode.Attributes.AddAttr("to", u)
	iqNode.Attributes.AddAttr("type", "get")
	pictureNode := newxxmp.EmptyNode("picture")
	pictureNode.Attributes.AddAttr("type", "preview")
	// set picture node to iq node
	iqNode.Children.AddNode(pictureNode)
	i.Node = iqNode
	return i
}

// 上传个人签名
func createIqState(id gtype.Int32, contact string) *IqNode {
	//<iq id='?' xmlns='status' type='set' to='s.whatsapp.net'><status>"+context+"</status></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "status")
	iqNode.Attributes.AddAttr("type", "set")
	iqNode.Attributes.AddAttr("to", "s.whatsapp.net")
	statusNode := newxxmp.EmptyNode("status")
	statusNode.SetData([]byte(contact))
	iqNode.Children.AddNode(statusNode)
	i.Node = iqNode
	return i
}

// 获取个性签名
func createIqGetState(id gtype.Int32, u string) *IqNode {
	//<iq id='00' xmlns='status' type='get' to='s.whatsapp.net'><status><user jid='85366311809@s.whatsapp.net'/></status></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "status")
	iqNode.Attributes.AddAttr("type", "get")
	iqNode.Attributes.AddAttr("to", "s.whatsapp.net")
	statusNode := newxxmp.EmptyNode("status")
	userNode := newxxmp.EmptyNode("user")
	userNode.Attributes.AddAttr("jid", u)
	statusNode.Children.AddNode(userNode)
	iqNode.Children.AddNode(statusNode)
	i.Node = iqNode
	return i
}

// createIq2Fa 两步验证
func createIq2Fa(id gtype.Int32, code, email string) *IqNode {
	//<iq to='s.whatsapp.net' id='5' xmlns='urn:xmpp:whatsapp:account' type='set'><2fa><code>671013</code><email></email></2fa></iq>
	i := &IqNode{id: id.Val(), promise: promise.New(nil)}
	// iq node
	iqNode := newxxmp.EmptyNode(NodeIq)
	iqNode.Attributes.AddAttr("to", "s.whatsapp.net")
	iqNode.Attributes.AddAttr("id", id.String())
	iqNode.Attributes.AddAttr("xmlns", "urn:xmpp:whatsapp:account")
	iqNode.Attributes.AddAttr("type", "set")

	fa2Node := newxxmp.EmptyNode("2fa")
	// code node
	codeNode := newxxmp.EmptyNode("code", []byte(code))
	fa2Node.Children.AddNode(codeNode)
	// email node
	emailNode := newxxmp.EmptyNode("email")
	if email != "" {
		emailNode = newxxmp.EmptyNode("email", []byte(email))
	}
	fa2Node.Children.AddNode(emailNode)
	iqNode.Children.AddNode(fa2Node)
	i.Node = iqNode
	return i
}

func NewIqProcessor() *IqProcessor {
	return &IqProcessor{
		_iqId:     gtype.NewInt32(0),
		_nodeList: gmap.NewIntAnyMap(true),
	}
}

// IqProcessor
type IqProcessor struct {
	_iqId     *gtype.Int32
	_nodeList *gmap.IntAnyMap
}

// reset
func (i *IqProcessor) reset() {
	//i._iqId.Set(0)
	i._nodeList.Clear()
}

// iqId
func (i *IqProcessor) iqId() gtype.Int32 {
	defer i._iqId.Add(1)
	return *i._iqId
}

// GetResult 可以重新定义超时时间 如果设置等待时间，回调函数将失效
func (i *IqProcessor) GetResult(id int, waitTime ...time.Duration) (promise.Any, error) {
	var _waitTime time.Duration
	value := i._nodeList.Get(id)
	if iPromise, ok := value.(_interface.IPromise); ok {
		if len(waitTime) > 0 {
			_waitTime = waitTime[0]
			t := gtype.NewInt32(int32(id))
			iPromise.SetPromise(i.catchTimeOut(*t, _waitTime))
			return iPromise.GetResult()
		} else {
			return iPromise.GetResult()
		}
	}
	return nil, IdNotExistError
}

// SaveNode
func (i *IqProcessor) SaveNode(id gtype.Int32, any interface{}) {
	i._nodeList.Set(int(id.Val()), any)
}

func (i *IqProcessor) SetNodeTimeOutRemove(
	id gtype.Int32, node interface{}, interval time.Duration, callBack func()) {
	if interval == 0 {
		// default 10 second
		interval = time.Second * 10
	}
	// add to list
	i._nodeList.Set(int(id.Val()), node)
	// add timer
	gtimer.AddOnce(interval, func() {
		if i.RemoveNode(int(id.Val())) != nil {
			// 移除成功回调
			callBack()
		}
	})
}

// RemoveNode
func (i *IqProcessor) RemoveNode(id int) interface{} {
	return i._nodeList.Remove(id)
}

// An error occurred to remove the node from the list
// 使用默认的promise 前提是promise被初始化 一旦发送错误就从列表删除节点
// 建议使用这个
func (i *IqProcessor) catchRemoveNode(promise *promise.Promise, id gtype.Int32) *promise.Promise {
	catch := promise.Catch(func(err error) error {
		if i.RemoveNode(int(id.Val())) == nil {
			return nil
		}
		log.Println("catchRemoveNode error", err, "remove node id->", id.String())
		return errors.New(err.Error() + "id -> " + id.String())
	})

	promise = catch

	return catch
}

// catchTimeOut
// 当超时,从列表移除节点 和上面 的catchRemoveNode 不同 catchTimeOut 创建了个新的 context timeout
// 可以重新定义超时时间
func (i *IqProcessor) catchTimeOut(id gtype.Int32, duration time.Duration) *promise.Promise {
	return promise.New(func(resolve func(promise.Any), reject func(error)) {
		timeout, _ := context.WithTimeout(context.Background(), duration)
		<-timeout.Done()
		if i.RemoveNode(int(id.Val())) == nil {
			return
		}
		log.Println("p2 catchTimeOut error", "remove node id->", id.String())
		reject(errors.New("run time our!" + " id -> " + id.String()))
	}).Catch(func(err error) error {
		// time out remove node

		return err
	})
}

// Handle 处理 Tag Iq相关 Node
func (i *IqProcessor) Handle(node *newxxmp.Node) error {
	log.Println("node信息", node)
	if node == nil {
		// TODO 返回错误吗
		return nil
	}
	if node.GetTag() != NodeIq {
		//TODO 不属于这个处理器的
		return errors.New("")
	}
	idNode := node.GetAttribute("id")
	if idNode == nil {
		return errors.New("id is nil")
	}
	iqIdStr := idNode.Value()
	if iqIdStr == "" {
		return errors.New("iqIdStr is null")
	}
	iqId, err := strconv.Atoi(iqIdStr)
	if err != nil {
		return err
	}
	// 尝试从列表中删除
	fmt.Println("remove item id==> ", iqId)
	item := i._nodeList.Remove(iqId)
	fmt.Println("remove item ==> ", item != nil)
	if item != nil {
		fmt.Println("item is not nil")
		if iqNode, ok := item.(*IqNode); ok {
			fmt.Print("go to Process")
			iqNode.Process(node)
		}
	} else {
		//TODO 处理其他不存在列表的

	}

	return nil
}

// BuilderIqUserKeys
func (i *IqProcessor) BuilderIqUserKeys(u []string, reason bool) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = crateIqUserKeys(u, iqId, reason)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	//// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq user keys time out id : %d", iqId.Val()))
	})
	return build
}

// BuilderIqConfig send xmlns for urn:xmpp:whatsapp:push
func (i *IqProcessor) BuilderIqConfig() (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqConfig(iqId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq usync contact time out id:%d", iqId.Val()))
	})
	return build
}

// BuilderIqConfigOne
func (i *IqProcessor) BuilderIqConfigOne() (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqConfigOne(iqId)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuilderIqConfigOne time out id:%d", iqId.Val()))
	})
	return build
}

// BuilderIqConfigTwo
func (i *IqProcessor) BuilderIqConfigTwo() (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqConfigTwo(iqId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq usync contact time out id:%d", iqId.Val()))
	})
	return build
}

// BuilderoptoutlistIqConfig
func (i *IqProcessor) BuilderoptoutlistIqConfig() (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createOptoutlistIq(iqId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq usync contact time out id:%d", iqId.Val()))
	})
	return build
}

// BuilderIqPing
func (i *IqProcessor) BuilderIqPing() (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqPing(iqId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq usync contact time out id:%d", iqId.Val()))
	})
	return build
}

// BuilderGetVerifiedName
func (i *IqProcessor) BuilderGetVerifiedName(jid string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createGetVerifiedName(iqId, jid)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuilderGetVerifiedName time out id:%d", iqId.Val()))
	})
	return build
}

// BuilderSendCategories
func (i *IqProcessor) BuilderSendCategories() (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createSendCategories(iqId)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq  BuilderSendCategories time out id:%d", iqId.Val()))
	})
	return build
}

// BuilderBusinessProfile
func (i *IqProcessor) BuilderBusinessProfile(categoryId string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createBusinessProfile(iqId, categoryId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuilderBusinessProfile time out id:%d", iqId.Val()))
	})
	return build
}

// BuilderBusinessProfileTow
func (i *IqProcessor) BuilderBusinessProfileTow(u string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createBusinessProfileTow(iqId, NewJid(u).Jid())
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*10))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq usync contact time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqCreateGroup
func (i *IqProcessor) BuildIqCreateGroup(u, subject string, participants []string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqGroup(iqId, u, subject, participants)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	//// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqCreateGroup time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqCreateGroupMember
func (i *IqProcessor) BuildIqCreateGroupMember(u string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqGroupMember(iqId, u)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqCreateGroupMember time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqGetGroupCode
func (i *IqProcessor) BuildIqGetGroupCode(u, groupId string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqGetGroupCode(iqId, groupId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqCreateGroupMember time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqSetGroupAdmin
func (i *IqProcessor) BuildIqSetGroupAdmin(u, groupId, toWid string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqSetGroupAdmin(iqId, groupId, toWid)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqSetGroupAdmin time out id:%d", iqId.Val()))
	})
	return build
}

// BuildEncrypt
func (i *IqProcessor) BuildEncrypt(u string) (build *IqNode) {
	iqId := i.iqId()
	subscribeNode := createBuildEncryptNode(iqId, u)
	return subscribeNode
}

// BuildIqSetGroupAdmin
func (i *IqProcessor) BuildIqSetDemoteGroupAdmin(u, groupId, toWid string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqDemoteGroupAdmin(iqId, groupId, toWid)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqSetGroupAdmin time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqLogOutGroup
func (i *IqProcessor) BuildIqLogOutGroup(u, groupId string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqLeaveGroup(iqId, groupId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqLogOutGroup time out id:%d", iqId.Val()))
	})
	return build
}

// BuildPresencesSubscribeNew
func (i *IqProcessor) BuildPresencesSubscribeNew(u string) (build *PresenceNode) {
	iqId := i.iqId()
	// create
	build = createPresencesSubscribeNew(iqId, u)
	build.SetPromise(i.catchTimeOut(iqId, time.Second*5))
	// save node to list
	i.SaveNode(iqId, build)
	return build
}

// BuildIqGroupDesc 设置群描述
func (i *IqProcessor) BuildIqGroupDesc(u, groupId string, desc string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqGroupDesc(iqId, groupId, desc)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqLogOutGroup time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqWg2Query 获取群成员
func (i *IqProcessor) BuildIqWg2Query(groupId string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqWg2Query(iqId, groupId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqWg2Query time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqAddGroup 邀请群成员
func (i *IqProcessor) BuildIqAddGroup(groupId string, participants ...string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqAddGroup(iqId, groupId, participants...)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqWg2Query time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqUSyncContact 同步联系人
func (i *IqProcessor) BuildIqUSyncContact(contacts []string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqUSync(iqId, contacts)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqWg2Query time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqUSyncContactAdd
func (i *IqProcessor) BuildIqUSyncContactAdd(contacts []string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqUSyncAdd(iqId, contacts)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq usync contact time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqUSyncContactInteractive
func (i *IqProcessor) BuildIqUSyncContactInteractive(contacts []string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqUSyncInteractive(iqId, contacts)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqWg2Query time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqUSyncSyncAddOneContacts
func (i *IqProcessor) BuildIqUSyncSyncAddOneContacts(contacts []string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqUSyncSyncAddOneContacts(iqId, contacts)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqUSyncSyncAddOneContacts time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqContactUSyncSyncAddOneContacts
func (i *IqProcessor) BuildIqContactUSyncSyncAddOneContacts(contacts []string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqContactUSyncSyncAddOneContacts(iqId, contacts)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqUSyncSyncAddOneContacts time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqUSyncSyncAddScanContacts
func (i *IqProcessor) BuildIqUSyncSyncAddScanContacts(contacts []string) (build *IqNode) {
	iqId := i.iqId()
	// create
	build = createIqUSyncSyncAddScanContacts(iqId, contacts)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqWg2Query time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqActive
func (i IqProcessor) BuildIqActive() (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqActive(iqId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqActive time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqIqSetEncryptKeys 上传812 对
func (i IqProcessor) BuildIqIqSetEncryptKeys(preKeys []*record.PreKey, skey *record.SignedPreKey, identityKey identity.Key, regId uint32) *IqNode {
	iqId := i.iqId()
	keys := createIqSetEncryptKeys(iqId, preKeys, skey, identityKey, regId)
	//keys.d,_ = hex.DecodeString("")
	// save node to list
	i.SaveNode(iqId, keys)
	return keys
}

// BuildIqSetProfilePicture 设置头像
func (i *IqProcessor) BuildIqSetProfilePicture(pictureData []byte, to string) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqSetProfilePicture(iqId, pictureData, to)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqSetProfilePicture time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqGetQr 获取二维码
func (i *IqProcessor) BuildIqGetQr() (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqGetQr(iqId)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqGetQr time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqNickName
func (i *IqProcessor) BuildIqNickName(name string) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqNickName(iqId, name)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqNickName time out id:%d", iqId.Val()))
	})
	return build
}

func (i *IqProcessor) BuildIqUpateBlock(toWid string, block bool) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqUpateBlock(iqId, toWid, block)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqUpateBlock time out id:%d", iqId.Val()))
	})
	return build
}

// BuildSetQrRevoke 重置
func (i *IqProcessor) BuildSetQrRevoke() (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqRevokeQr(iqId)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildScanCode time out id:%d", iqId.Val()))
	})
	return build
}

// BuildScanCode 扫码二维码
func (i *IqProcessor) BuildScanCode(code string, opCode int32) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqScanCode(iqId, code, opCode)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildScanCode time out id:%d", iqId.Val()))
	})
	return build
}

// InviteCode 邀请code
func (i *IqProcessor) BuildInviteCode(code string, toWid string) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqInvite(iqId, toWid, code)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildScanCode time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqMediaConIq 获取CDN
func (i *IqProcessor) BuildIqMediaConIq() (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqMediaCon(iqId)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqMediaConIq time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqGetProfilePicture 获取头像
func (i *IqProcessor) BuildIqGetProfilePicture(to string) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqGetPicture(iqId, to)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqGetProfilePicture time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqGetProfilePicture 获取头像
func (i *IqProcessor) BuildIqGetProfilePreview(to string) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqGetPreview(iqId, to)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqGetProfilePicture time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqCreateIqState 设置个性签名
func (i *IqProcessor) BuildIqCreateIqState(contact string) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqState(iqId, contact)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqCreateIqState time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIqCreateIqGetState 获取个性签名
func (i *IqProcessor) BuildIqCreateIqGetState(u string) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIqGetState(iqId, u)
	/*build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	i.SaveNode(iqId, build)*/
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqCreateIqGetState time out id:%d", iqId.Val()))
	})
	return build
}

// BuildIq2Fa 两步验证
func (i *IqProcessor) BuildIq2Fa(code string, email string) (build *IqNode) {
	iqId := i.iqId()
	//create
	build = createIq2Fa(iqId, code, email)
	//build.SetPromise(i.catchTimeOut(iqId, time.Second*30))
	// save node to list
	//i.SaveNode(iqId, build)
	i.SetNodeTimeOutRemove(iqId, build, time.Second*10, func() {
		build.promise.Reject(fmt.Errorf("iq BuildIqCreateIqGetState time out id:%d", iqId.Val()))
	})
	return build
}
