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
	"runtime"
	"sync"
	"time"

	"github.com/StarAurryon/lpedit-lib/hw"
	"github.com/StarAurryon/lpedit-lib/model/pod"
	"github.com/StarAurryon/lpedit-lib/model/pod/message"
	"github.com/StarAurryon/lpedit-lib/status"
)

const defaultQueueSize = 100

type Controller interface {
	IsStarted() bool
	Start(deviceName string)
	Stop()

	SetNotify(n func(Notification))

	GetCurrentDevice() string
	ListDevices() [][]string

	GetAmpType() []string
	GetPedalType() map[string][]string
	GetPod() *pod.Pod

	// Read runs f with the model locked. Callers outside the library never take
	// the lock themselves: the whole tree hangs off one mutex, so a read that is
	// not covered by it can observe a half applied message.
	Read(f func(*pod.Pod))

	SetAmpActive(id uint32, active bool)
	SetAmpParameterValue(id uint32, pid uint32, value string) error
	SetAmpType(id uint32, name string)
	SetCurrentPresetName(name string)
	SetCabParameterValue(id uint32, pid uint32, value string) error
	SetCabType(id uint32, name string)
	SetDTClass(dtID int, value string) error
	SetDTClass2(ampID uint32, value string) error
	SetDTMode(dtID int, value string) error
	SetDTMode2(ampID uint32, value string) error
	SetDTTopology(dtID int, value string) error
	SetDTTopology2(ampID uint32, value string) error
	SetPedalActive(id uint32, active bool)
	SetPedalBoardItemActive(id uint32, active bool)
	SetPedalBoardItemParameterValue(id uint32, pid uint32, value string) error
	SetPedalBoardItemParameterValueMin(id uint32, pid uint32, value string) error
	SetPedalBoardItemParameterValueMax(id uint32, pid uint32, value string) error
	SetPedalBoardItemPosition(id uint32, pos uint16, posType pod.PedalBoardItemPosition)
	SetPedalBoardItemType(id uint32, fxType string, fxModel string)
	SetPedalBoardParameterValue(pid uint32, value string) error
	SetPedalParameterValue(id uint32, pid uint32, value string) error
	SetPedalType(id uint32, fxType string, fxModel string)

	QueryAllPresets(async bool)
	QueryAllSets(async bool)
	QueryCurrentPreset(async bool)
	QueryCurrentPresetID(async bool)
	QueryCurrentSetID(async bool)
	QueryPreset(async bool, presetID uint16, setID uint16)
	ReloadPreset()
	SetPreset(presetID uint8, setID uint8)
	SavePreset()
}

type controller struct {
	startStopMutex sync.Mutex

	// mux guards the model: the controller is the only one who applies
	// messages to it, so the lock belongs here rather than in the model.
	mux sync.Mutex

	ctx     context.Context
	wg      sync.WaitGroup
	stop    func()
	started bool

	notificationCtx  context.Context
	notificationStop func()
	notificationWg   sync.WaitGroup

	deviceName string
	device     hw.Hwdep

	pod *pod.Pod

	notifyApp func(Notification) // notifyCallBack

	notificationQueue   chan Notification
	writeQueue          chan []message.RawMessage
	requestSyncResponse chan chan struct{}

	// lastLoadPreset is the payload of the last PresetLoad received: writing a
	// preset back needs the fields the model does not describe.
	lastLoadPreset []byte
}

// Notification reports what changed. Data is nil when the status carries no
// object, and Progress is set only for status.Progress: it is a controller
// concept, not something the protocol produces.
type Notification struct {
	Status   status.St
	Data     pod.Data
	Progress int
	Err      error
}

func New() Controller {
	c := &controller{pod: pod.NewPod(), started: false, stop: func() {}}

	c.notificationCtx, c.notificationStop = context.WithCancel(context.Background())

	c.notificationLoop()
	runtime.SetFinalizer(c, finalize)

	return c
}

func finalize(c *controller) {
	c.notificationStop()
}

func (c *controller) GetPod() *pod.Pod {
	return c.pod
}

func (c *controller) Read(f func(*pod.Pod)) {
	c.mux.Lock()
	defer c.mux.Unlock()
	f(c.pod)
}

func (c *controller) GetCurrentDevice() string { return c.device.GetDevice() }

func (c *controller) GetAmpType() []string {
	return pod.GetAmpType()
}

func (c *controller) GetPedalType() map[string][]string {
	return pod.GetPedalType()
}

func (c *controller) ListDevices() [][]string {
	return hw.ListHWDev()
}

func (c *controller) IsStarted() bool {
	return c.started
}

func (c *controller) SetNotify(n func(Notification)) {
	c.notifyApp = n
}

func (c *controller) Start(dev string) {
	if ok := c.startStopMutex.TryLock(); !ok {
		return
	}
	defer c.startStopMutex.Unlock()

	c.ctx, c.stop = context.WithCancel(context.Background())

	if err := c.device.Open(dev); err != nil {
		c.sendNotification(status.ErrorStop, nil, fmt.Errorf("could not open device %s: %s", dev, err))
		c.stop()
		return
	}

	c.started = true
	c.sendNotification(status.NormalStart, nil, nil)
	c.readRawMessageLoop()
	c.writeRawMessageLoop()
	c.initPOD()
}

func (c *controller) Stop() {
	if ok := c.startStopMutex.TryLock(); !ok {
		return
	}
	defer c.startStopMutex.Unlock()

	c.stop()
	c.wg.Wait()

	err := c.device.Close()
	c.started = false

	if err != nil {
		c.sendNotification(status.ErrorStop, nil, fmt.Errorf("could not close device %s: %s", c.deviceName, err))
		log.Println(fmt.Errorf("could not close device %s: %s", c.deviceName, err))
	} else {
		c.sendNotification(status.NormalStop, nil, nil)
	}
}

func (c *controller) parseMessage(rm *message.RawMessage) {
	data := rm.GetData()

	c.mux.Lock()
	ct, obj, err := message.Parse(c.pod, data)
	c.mux.Unlock()

	if ct == status.PresetLoad {
		c.lastLoadPreset = data
	}
	c.sendNotification(ct, obj, err)

	select {
	case resp := <-c.requestSyncResponse:
		resp <- struct{}{}
	default:
	}
}

func (c *controller) enqueue(n Notification) {
	select {
	case <-c.ctx.Done():
	case c.notificationQueue <- n:
	}
}

func (c *controller) sendNotification(nType status.St, data pod.Data, err error) {
	c.enqueue(Notification{Status: nType, Data: data, Err: err})
}

func (c *controller) sendProgress(progress int) {
	c.enqueue(Notification{Status: status.Progress, Progress: progress})
}

func (c *controller) notificationLoop() {
	c.notificationQueue = make(chan Notification, defaultQueueSize)
	c.notificationWg.Add(1)

	go func() {
		defer close(c.notificationQueue)
		defer c.notificationWg.Done()

		for {
			select {
			case <-c.notificationCtx.Done():
				return
			case n := <-c.notificationQueue:
				if n.Err != nil {
					log.Println(n.Err)
				}
				if c.notifyApp != nil {
					c.notifyApp(n)
				}
			}
		}
	}()
}

func (c *controller) readRawMessageLoop() {
	c.wg.Add(1)

	c.requestSyncResponse = make(chan chan struct{}, 1)

	go func() {
		defer c.wg.Done()
		defer close(c.requestSyncResponse)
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
			case data := <-c.device.ReadQueue():
				_m := message.NewRawMessage(data)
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

// sendMessage queues a frame. A generation error is logged and nothing is sent:
// the generator already reports why.
func (c *controller) sendMessage(frame []byte, err error, async bool, ukno0 uint8, ukno1 uint8) {
	if err != nil {
		log.Println(err)
		return
	}

	rms := message.NewRawMessages(frame, ukno0, ukno1)
	var resp chan struct{}

	if !async {
		resp = make(chan struct{}, 1)
		defer close(resp)
		select {
		case <-c.ctx.Done():
		case c.requestSyncResponse <- resp:
		}
	}

	select {
	case <-c.ctx.Done():
	case c.writeQueue <- rms:
	}

	if !async {
		select {
		case <-c.ctx.Done():
		case <-resp:
		}
	}
}

func (c *controller) writeRawMessageLoop() {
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
