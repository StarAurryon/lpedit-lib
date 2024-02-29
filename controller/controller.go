/*
 * Copyright (C) 2020 Nicolas SCHWARTZ
 *
 * This library is free software; you can redistribute it and/or
 * modify it under the terms of the GNU Lesser General Public
 * License as published by the Free Software Foundation; either
 * version 2 of the License, or (at your option) any later version.
 *
 * This library is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU
 * Lesser General Public License for more details.
 *
 * You should have received a copy of the GNU General Public
 * License along with this library; if not, write to the Free Software
 * Foundation, Inc., 51 Franklin St, Fifth Floor, Boston, MA 02110-1301, USA
 */

package controller

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/StarAurryon/lpedit-lib/hw"
	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message"
)

type Controller struct {
	ctx  context.Context
	stop func()

	pod      *pod.Pod
	dev      string
	hwdep    hw.Hwdep
	notifyCB func(error, int, interface{}) // notifyCallBack
	//Status
	started bool
	//Threads
	wg sync.WaitGroup

	readQueue  chan *message.RawMessage
	writeMux   sync.Mutex
	writeQueue chan *message.RawMessage
	//Query sync
	syncModeChan chan int
	syncMode     bool
	//DirtyHack
	lastLoadPreset *message.PresetLoad
}

func NewController() *Controller {
	c := &Controller{pod: pod.NewPod(), started: false, stop: func() {}}
	c.syncModeChan = make(chan int, 10)
	return c
}

func (c *Controller) GetPod() *pod.Pod {
	return c.pod
}

func (c *Controller) GetCurrentDevice() string { return c.hwdep.GetDevice() }

func (c *Controller) GetAmpType() []string {
	return pod.GetAmpType()
}

func (c *Controller) GetPedalType() map[string][]string {
	return pod.GetPedalType()
}

func (c *Controller) ListDevices() [][]string {
	return hw.ListHWDev()
}

func (c *Controller) IsStarted() bool {
	return c.started
}

func (c *Controller) SetNotify(n func(error, int, interface{})) {
	c.notifyCB = n
}

func (c *Controller) Start(dev string) {
	c.ctx, c.stop = context.WithCancel(context.Background())

	c.readQueue = make(chan *message.RawMessage, 100)
	c.writeQueue = make(chan *message.RawMessage, 100)

	if err := c.hwdep.Open(dev); err != nil {
		c.notify(fmt.Errorf("could not open device %s: %s", dev, err),
			sg.StatusErrorStop(), nil)
		c.stop()
		return
	}

	c.started = true
	c.notify(nil, sg.StatusNormalStart(), nil)
	c.readRawMessageLoop()
	c.processRawMessageLoop()
	c.writeRawMessageLoop()
}

func (c *Controller) Stop() {
	c.stop()
	c.wg.Wait()
	c.started = false

	close(c.readQueue)
	close(c.writeQueue)
	if c.hwdep.IsOpen() {
		if err := c.hwdep.Close(); err != nil {
			c.notify(fmt.Errorf("could not close device %s: %s", c.dev, err),
				sg.StatusErrorStop(), nil)
		} else {
			c.notify(nil, sg.StatusNormalStop(), nil)
		}
	}
}

func (c *Controller) notify(err error, ntype int, obj interface{}) {
	n := func(err error, ntype int, obj interface{}) {
		if err != nil {
			log.Println(err)
		}
		if c.notifyCB != nil {
			c.notifyCB(err, ntype, obj)
		}
	}
	go n(err, ntype, obj)
}

func (c *Controller) parseMessage(rm *message.RawMessage) {
	m, err := message.NewMessage(*rm)
	if err != nil {
		log.Println(err)
		return
	}
	switch pl := m.(type) {
	case *message.PresetLoad:
		c.lastLoadPreset = pl
	}
	m.LogInfo()
	c.pod.LockData()
	ct, obj, err := m.Parse(c.pod)
	c.pod.UnlockData()
	c.notify(err, ct, obj)
	if c.syncMode {
		c.syncModeChan <- 0
	}
}

func (c *Controller) processRawMessageLoop() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		var m *message.RawMessage

		for {
			select {
			case <-c.ctx.Done():
				return
			case <-time.After(10 * time.Millisecond):
				if m != nil {
					go c.parseMessage(m)
					m = nil
				}
			case _m := <-c.readQueue:
				switch _m.GetType() {
				case message.RawMessageBegin:
					if m != nil {
						go c.parseMessage(m)
					}
					m = _m
				case message.RawMessageExt:
					if m != nil {
						m.Extend(_m)
					}
				}
			}
		}
	}()
}

func (c *Controller) readRawMessageLoop() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case <-c.ctx.Done():
				return
			default:
				buf := c.hwdep.Read(1000)
				if len(buf) == 0 {
					time.Sleep(1 * time.Millisecond)
					continue
				}
				c.readQueue <- message.NewRawMessage(buf)
			}
		}
	}()
}

func (c *Controller) writeMessage(m message.IMessage, ukno0 uint8, ukno1 uint8) {
	rms := message.NewRawMessages(m, ukno0, ukno1)
	c.writeMux.Lock()
	for _, rm := range rms {
		c.writeQueue <- rm
	}
	c.writeMux.Unlock()
}

func (c *Controller) writeRawMessageLoop() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case <-c.ctx.Done():
				return
			case m := <-c.writeQueue:
				log.Println("Writing raw message")
				m.LogInfo()
				c.hwdep.Write(m.Export())
			}
		}
	}()
}
