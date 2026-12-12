//go:build linux
// +build linux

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

package hw

// #cgo LDFLAGS: -lasound
/*
#include <fcntl.h>
#include <sys/types.h>
#include <sys/stat.h>
#include <stdarg.h>
#include <stdlib.h>

#include <alsa/asoundlib.h>
#include <alsa/error.h>
#include <alsa/hwdep.h>

*/
import "C"
import (
	"context"
	"fmt"
	"sync"
	"unsafe"

	"github.com/StarAurryon/lpedit-lib/model/pod/message"
)

func ListHWDev() [][]string {
	cardsName := [][]string{}
	var card C.int = -1
	iface := C.CString("pcm")
	defer C.free(unsafe.Pointer(iface))
	var handle *C.snd_ctl_t
	var info *C.snd_ctl_card_info_t
	C.snd_ctl_card_info_malloc(&info)

	for C.snd_card_next(&card) >= 0 && card >= 0 {
		name := C.CString(fmt.Sprintf("hw:%d", card))
		if C.snd_ctl_open(&handle, name, 0) >= 0 {
			if C.snd_ctl_card_info(handle, info) >= 0 {
				cardName := C.GoString(C.snd_ctl_card_info_get_id(info))
				cardFName := C.GoString(C.snd_ctl_card_info_get_name(info))
				cardsName = append(cardsName, []string{
					fmt.Sprintf("hw:%s", cardName),
					fmt.Sprintf("%s (hw:%d)", cardFName, card),
				})
			}
			C.snd_ctl_close(handle)
		}
		C.free(unsafe.Pointer(name))
	}
	C.snd_ctl_card_info_free(info)
	return cardsName
}

type Hwdep struct {
	hwdep   *C.snd_hwdep_t
	started bool
	dev     string

	ctx  context.Context
	wg   sync.WaitGroup
	stop func()

	openCloseMutex sync.Mutex

	readQueue  chan []byte
	writeQueue chan writeRequest
}

type writeRequest struct {
	data     []byte
	response chan int
}

func (h *Hwdep) Close() error {
	if ok := h.openCloseMutex.TryLock(); !ok {
		return nil
	}
	defer h.openCloseMutex.Unlock()

	if h.hwdep == nil {
		return nil
	}

	h.stop()

	frame, err := message.GenStatusQuerySetID()
	if err != nil {
		return err
	}

	for _, rm := range message.NewRawMessages(frame, 0, 0) {
		data := rm.Export()
		C.snd_hwdep_write(h.hwdep, unsafe.Pointer(&data[0]), C.ulong(len(data)))
	}

	h.wg.Wait()

	var cerr C.int = C.snd_hwdep_close(h.hwdep)
	if cerr < 0 {
		return fmt.Errorf(C.GoString(C.snd_strerror(cerr)))
	}

	h.hwdep = nil
	return nil
}

func (h *Hwdep) GetDevice() string { return h.dev }
func (h *Hwdep) IsOpen() bool      { return h.hwdep != nil }

func (h *Hwdep) Open(dev string) error {
	if ok := h.openCloseMutex.TryLock(); !ok {
		return nil
	}
	defer h.openCloseMutex.Unlock()

	if h.hwdep != nil {
		return fmt.Errorf("device is already open")
	}
	h.dev = dev
	c_dev := C.CString(dev)
	defer C.free(unsafe.Pointer(c_dev))
	var err C.int = C.snd_hwdep_open(&h.hwdep, c_dev, C.O_RDWR)
	if err < 0 {
		return fmt.Errorf(C.GoString(C.snd_strerror(err)))
	}

	h.ctx, h.stop = context.WithCancel(context.Background())
	h.readLoop()
	h.writeLoop()

	return nil
}

func (h *Hwdep) ReadQueue() chan []byte { return h.readQueue }

func (h *Hwdep) readLoop() {
	h.wg.Add(1)

	h.readQueue = make(chan []byte, 100)

	go func() {
		defer h.wg.Done()

		defer func() {
			close(h.readQueue)
			h.readQueue = nil
		}()

		for {
			select {
			case <-h.ctx.Done():
				return
			default:
				data := h.read(1000)
				if len(data) > 0 {
					h.readQueue <- data
				}
			}
		}
	}()
}

func (h *Hwdep) read(size int) []byte {
	buf := make([]byte, size)
	copied := int(C.snd_hwdep_read(h.hwdep, unsafe.Pointer(&buf[0]),
		C.ulong(size)))
	if copied <= 0 {
		return nil
	}
	return buf[:copied]
}

func (h *Hwdep) writeLoop() {
	h.wg.Add(1)
	h.writeQueue = make(chan writeRequest, 100)

	go func() {
		defer h.wg.Done()

		defer func() {
			close(h.writeQueue)
			h.writeQueue = nil
		}()

		for {
			select {
			case <-h.ctx.Done():
				return
			case wr := <-h.writeQueue:
				n := int(C.snd_hwdep_write(h.hwdep, unsafe.Pointer(&wr.data[0]), C.ulong(len(wr.data))))
				select {
				case <-h.ctx.Done():
					return
				case wr.response <- n:
				}
			}
		}
	}()
}

func (h *Hwdep) Write(data []byte) int {
	wr := writeRequest{
		data:     data,
		response: make(chan int, 1),
	}
	defer close(wr.response)

	select {
	case <-h.ctx.Done():
		return 0
	case h.writeQueue <- wr:
	}

	select {
	case <-h.ctx.Done():
		return 0
	case n := <-wr.response:
		return n
	}
}
