// Author: Ken <kan.zhang-cn@hotmail.com>

package node

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	_interface "ws-go/protocol/iface"
	"ws-go/protocol/newxxmp"

	"github.com/gogf/gf/container/gqueue"
)

type processor struct {
	ctx           context.Context
	cancel        context.CancelFunc
	close         bool
	segmentOutput _interface.SegmentOutputProcessor
	sendQueue     *gqueue.Queue
}

func Processor(s _interface.SegmentOutputProcessor) *processor {
	ctx, cancel := context.WithCancel(context.Background())
	p := &processor{
		ctx:           ctx,
		cancel:        cancel,
		segmentOutput: s,
		sendQueue:     gqueue.New(10),
	}

	// run
	go p.runSendQueue()
	return p
}

// Close
func (p *processor) Close() {
	if !p.close {
		p.close = true
		p.cancel()
		p.sendQueue.Close()
	}
}

// SendBuilder
func (p *processor) SendBuilder(b _interface.NodeBuilder) {
	// Confirm whether the queue is closed and build
	if p.close || b == nil {
		return
	}
	p.sendQueue.Push(b)
}

// SendData 这个应该放到 NetWork里
func (p *processor) SendData(d []byte) error {
	err := p.segmentOutput.WriteSegmentOutputData(d)
	if err != nil {
		log.Printf("Failed to send data: %v", err)
	}
	return err
}

// runSendChan
func (p *processor) runSendQueue() {
	defer func() {
		if r := recover(); r != nil {
			//打印错误堆栈信息
			log.Printf("runSendQueue panic: %v\n", r)
		}
	}()

	for {
		select {
		case <-p.ctx.Done():
			log.Println("Exit run send queue due to context done.")
			return
		default:
			v := p.sendQueue.Pop()
			if v == nil {
				continue
			}
			if builder, ok := v.(_interface.NodeBuilder); ok {
				nodeData, err := builder.Builder()
				decodeNode, err := newxxmp.XMMPDecodeNode(nodeData)
				fmt.Println("SendData bytes:", hex.EncodeToString(nodeData))
				fmt.Println("SendData :", decodeNode.GetString())
				err = p.SendData(nodeData)
				if err != nil {
					if err == io.EOF {
						log.Println("Connection closed.")
						return
					}
					if ipromise, ok := v.(_interface.IPromise); ok {
						if promise := ipromise.GetPromise(); promise != nil {
							promise.Reject(err)
						}
					}
				}
			} else {
				log.Println("I got the wrong object", v)
			}
		}
	}
}
