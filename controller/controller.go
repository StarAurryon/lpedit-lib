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

const defaultQueueSize = 100

type Controller struct {
	ctx     context.Context
	wg      sync.WaitGroup
	stop    func()
	started bool

	deviceName string
	device     hw.Hwdep

	pod *pod.Pod

	notifyApp func(int, interface{}, error) // notifyCallBack

	notificationQueue chan notification
	readQueue         chan *message.RawMessage
	writeQueue        chan []message.RawMessage
	//Query sync
	syncModeChan chan int
	syncMode     bool
	//DirtyHack
	lastLoadPreset *message.PresetLoad
}

type notification struct {
	nType int
	obj   interface{}
	err   error
}

func NewController() *Controller {
	c := &Controller{pod: pod.NewPod(), started: false, stop: func() {}}
	c.syncModeChan = make(chan int, 10)
	return c
}

func (c *Controller) GetPod() *pod.Pod {
	return c.pod
}

func (c *Controller) GetCurrentDevice() string { return c.device.GetDevice() }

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

func (c *Controller) SetNotify(n func(int, interface{}, error)) {
	c.notifyApp = n
}

func (c *Controller) Start(dev string) {
	c.ctx, c.stop = context.WithCancel(context.Background())

	c.notificationLoop()

	if err := c.device.Open(dev); err != nil {
		c.sendNotification(sg.StatusErrorStop(), nil, fmt.Errorf("could not open device %s: %s", dev, err))
		c.stop()
		return
	}

	c.started = true
	c.sendNotification(sg.StatusNormalStart(), nil, nil)
	c.readRawMessageLoop()
	c.processRawMessageLoop()
	c.writeRawMessageLoop()
}

func (c *Controller) Stop() {
	c.stop()
	c.wg.Wait()
	c.started = false

	if c.device.IsOpen() {
		if err := c.device.Close(); err != nil {
			c.sendNotification(sg.StatusErrorStop(), nil, fmt.Errorf("could not close device %s: %s", c.deviceName, err))
		} else {
			c.sendNotification(sg.StatusNormalStop(), nil, nil)
		}
	}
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
	c.sendNotification(ct, obj, err)
	if c.syncMode {
		c.syncModeChan <- 0
	}
}

func (c *Controller) sendNotification(nType int, obj interface{}, err error) {
	n := notification{nType: nType, obj: obj, err: err}
	select {
	case <-c.ctx.Done():
	case c.notificationQueue <- n:
	}
}

func (c *Controller) notificationLoop() {
	c.notificationQueue = make(chan notification, defaultQueueSize)
	c.wg.Add(1)

	go func() {
		defer close(c.notificationQueue)
		defer c.wg.Done()

		for {
			select {
			case <-c.ctx.Done():
				return
			case n := <-c.notificationQueue:
				if n.err != nil {
					log.Println(n.err)
				}
				if c.notifyApp != nil {
					c.notifyApp(n.nType, n.obj, n.err)
				}
			}
		}
	}()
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
	c.readQueue = make(chan *message.RawMessage, defaultQueueSize)
	c.wg.Add(1)

	go func() {
		defer close(c.readQueue)
		defer c.wg.Done()

		for {
			select {
			case <-c.ctx.Done():
				return
			default:
				buf := c.device.Read(1000)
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
	select {
	case <-c.ctx.Done():
	case c.writeQueue <- rms:
	}
}

func (c *Controller) writeRawMessageLoop() {
	c.writeQueue = make(chan []message.RawMessage, defaultQueueSize)
	c.wg.Add(1)

	writeRawMessage := func(rm message.RawMessage) (done bool) {
		for {
			select {
			case <-c.ctx.Done():
				return true
			default:
				log.Println("Writing raw message")
				rm.LogInfo()
				c.device.Write(rm.Export())
				return false
			}
		}
	}

	go func() {
		defer close(c.writeQueue)
		defer c.wg.Done()

		for {
			select {
			case <-c.ctx.Done():
				return
			case rms := <-c.writeQueue:
				for _, rm := range rms {
					if done := writeRawMessage(rm); done {
						break
					}
				}
			}
		}
	}()
}
