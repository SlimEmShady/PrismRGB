package main

import (
	"fmt"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var hid = syscall.NewLazyDLL("hid.dll")
var cfgMgr = syscall.NewLazyDLL("cfgmgr32.dll")
var col = regexp.MustCompile("(?i)&col[0-9a-f]{2}")
var collectionTail = regexp.MustCompile("(?i)&[0-9a-f]{4}#")

type endpointHID struct {
	path string
	size int
}

func collections() map[string][]endpointHID {
	out := map[string][]endpointHID{}
	var guid syscall.GUID
	hid.NewProc("HidD_GetHidGuid").Call(uintptr(unsafe.Pointer(&guid)))
	var n uint32
	rc, _, _ := cfgMgr.NewProc("CM_Get_Device_Interface_List_SizeW").Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&guid)), 0, 0)
	if rc != 0 || n < 2 || n > 4<<20 {
		stage("Liste HID indisponible · CM %d", rc)
		return out
	}
	list := make([]uint16, n)
	rc, _, _ = cfgMgr.NewProc("CM_Get_Device_Interface_ListW").Call(uintptr(unsafe.Pointer(&guid)), 0, uintptr(unsafe.Pointer(&list[0])), uintptr(n), 0)
	if rc != 0 {
		stage("Énumération HID · CM %d", rc)
		return out
	}
	for len(list) > 1 && list[0] != 0 {
		i := 0
		for i < len(list) && list[i] != 0 {
			i++
		}
		if i == len(list) {
			break
		}
		path := strings.ToLower(syscall.UTF16ToString(list[:i]))
		list = list[i+1:]
		if !strings.Contains(path, "vid_046d&") {
			continue
		}
		size := reportSize(path)
		if size == 0 {
			continue
		}
		key := groupID(path)
		out[key] = append(out[key], endpointHID{path, size})
	}
	return out
}
func reportSize(path string) int {
	h, e := syscall.CreateFile(wide(path), 0, 3, nil, 3, 0, 0)
	if e != nil {
		stage("Accès aux caractéristiques refusé · %v", e)
		return 0
	}
	defer syscall.CloseHandle(h)
	var data uintptr
	ok, _, _ := hid.NewProc("HidD_GetPreparsedData").Call(uintptr(h), uintptr(unsafe.Pointer(&data)))
	if ok == 0 {
		return 0
	}
	defer hid.NewProc("HidD_FreePreparsedData").Call(data)
	var caps [64]uint16
	status, _, _ := hid.NewProc("HidP_GetCaps").Call(data, uintptr(unsafe.Pointer(&caps)))
	if uint32(status) != 0x110000 {
		stage("HidP_GetCaps · 0x%X", uint32(status))
		return 0
	}
	if caps[1]&0xff00 != 0xff00 {
		return 0
	}
	stage("HID %04X/%04X · entrée %d, sortie %d", caps[1], caps[0], caps[2], caps[3])
	if caps[2] != caps[3] {
		return 0
	}
	if caps[0] == 1 && caps[2] == 7 || caps[0] == 2 && caps[2] == 20 {
		return int(caps[2])
	}
	return 0
}

type channelHID struct {
	h syscall.Handle
	n int
}
type receiver struct {
	ports           []channelHID
	packets         chan []byte
	stop            chan struct{}
	wg              sync.WaitGroup
	until           time.Time
	seq             byte
	writes, replies int
}

func openReceiver(paths []endpointHID, until time.Time) *receiver {
	r := &receiver{packets: make(chan []byte, 64), stop: make(chan struct{}), until: until, seq: 8}
	for _, p := range paths {
		h, e := syscall.CreateFile(wide(p.path), syscall.GENERIC_READ|syscall.GENERIC_WRITE, 3, nil, 3, syscall.FILE_FLAG_OVERLAPPED, 0)
		if e == nil {
			r.ports = append(r.ports, channelHID{h, p.size})
		} else {
			stage("Ouverture %d octets · %v", p.size, e)
		}
	}
	for _, c := range r.ports {
		r.wg.Add(1)
		go func(c channelHID) {
			defer r.wg.Done()
			for {
				select {
				case <-r.stop:
					return
				default:
				}
				b := make([]byte, c.n)
				if transfer(c.h, b, false, 120) {
					select {
					case r.packets <- b:
					case <-r.stop:
						return
					}
				} else {
					time.Sleep(time.Millisecond)
				}
			}
		}(c)
	}
	return r
}
func (r *receiver) close() {
	close(r.stop)
	r.wg.Wait()
	stage("Échanges HID++ · %d envois, %d réponses", r.writes, r.replies)
	for _, c := range r.ports {
		syscall.CloseHandle(c.h)
	}
}

var createEvent = kernel.NewProc("CreateEventW")
var resultIO = kernel.NewProc("GetOverlappedResult")

func transfer(h syscall.Handle, b []byte, write bool, timeout uint32) bool {
	ev, _, _ := createEvent.Call(0, 1, 0, 0)
	if ev == 0 {
		return false
	}
	defer syscall.CloseHandle(syscall.Handle(ev))
	ov := &syscall.Overlapped{HEvent: syscall.Handle(ev)}
	var pin runtime.Pinner
	pin.Pin(ov)
	pin.Pin(&b[0])
	defer pin.Unpin()
	var done uint32
	fn := syscall.ReadFile
	if write {
		fn = syscall.WriteFile
	}
	err := fn(h, b, &done, ov)
	if err == syscall.ERROR_IO_PENDING {
		status, _ := syscall.WaitForSingleObject(ov.HEvent, timeout)
		if status != 0 {
			syscall.CancelIoEx(h, ov)
		}
		ok, _, _ := resultIO.Call(uintptr(h), uintptr(unsafe.Pointer(ov)), uintptr(unsafe.Pointer(&done)), 1)
		if ok == 0 || status != 0 {
			return false
		}
	} else if err != nil {
		return false
	}
	return int(done) == len(b)
}

// Use the Windows device container to join short and long HID collections.
// The identifier stays inside this worker. Only a hash is cached in memory.
func groupID(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, `\\?\`), "#")
	if len(parts) >= 3 {
		inst := wide(strings.Join(parts[:3], `\`))
		var node uint32
		rc, _, _ := cfgMgr.NewProc("CM_Locate_DevNodeW").Call(uintptr(unsafe.Pointer(&node)), uintptr(unsafe.Pointer(inst)), 0)
		if rc == 0 {
			key := struct {
				Fmt syscall.GUID
				Pid uint32
			}{syscall.GUID{Data1: 0x8c7ed206, Data2: 0x3f8a, Data3: 0x4827, Data4: [8]byte{0xb3, 0xab, 0xae, 0x9e, 0x1f, 0xae, 0xfc, 0x6c}}, 2}
			var guid [16]byte
			var typ uint32
			n := uint32(16)
			rc, _, _ = cfgMgr.NewProc("CM_Get_DevNode_PropertyW").Call(uintptr(node), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&n)), 0)
			if rc == 0 && n == 16 && guid != [16]byte{} {
				return id(string(guid[:]))
			}
		}
	}
	return id(collectionTail.ReplaceAllString(col.ReplaceAllString(path, ""), "#"))
}
func (r *receiver) request(slot, feature, op byte, args ...byte) []byte {
	for _, size := range []int{20, 7} {
		for _, c := range r.ports {
			if time.Now().After(r.until) {
				return nil
			}
			if c.n != size {
				continue
			}
			r.seq = 0x0b
			if size == 7 {
				r.seq = 0x0c
			}
			msg := make([]byte, size)
			msg[0] = 0x10
			if size == 20 {
				msg[0] = 0x11
			}
			msg[1] = slot
			msg[2] = feature
			msg[3] = op<<4 | r.seq
			copy(msg[4:], args)
			if !transfer(c.h, msg, true, 250) {
				continue
			}
			r.writes++
			timer := time.NewTimer(320 * time.Millisecond)
		wait:
			for {
				select {
				case <-timer.C:
					break wait
				case b := <-r.packets:
					data, matched := matchReply(b, slot, feature, msg[3])
					if !matched {
						continue
					}
					timer.Stop()
					r.replies++
					if data != nil {
						return data
					}
					if size == 7 && (b[2] == 0x8f || b[5] == 0x06) {
						return nil
					}
					break wait
				}
			}
		}
	}
	return nil
}
func probeDevices(req sampleRequest) sampleReport {
	until := time.Now().Add(10 * time.Second)
	if req.Hints == nil {
		req.Hints = map[string]hint{}
	}
	out := sampleReport{Results: map[string]Battery{}, Hints: req.Hints}
	stage("Recherche des interfaces Logitech")
	groups := collections()
	stage("%d groupe(s) USB compatibles", len(groups))
	if len(groups) == 0 {
		out.Error = "Aucune interface HID++ Logitech compatible trouvée."
		return out
	}
	ports, writes, replies := 0, 0, 0
	for key, paths := range groups {
		if time.Now().After(until) || len(out.Results) == len(req.Want) {
			break
		}
		stage("Ouverture du récepteur · %d canal(aux)", len(paths))
		r := openReceiver(paths, until)
		ports += len(r.ports)
		slots := []byte{1, 2, 255}
		for k, h := range req.Hints {
			if h.Group == key && req.Want[k] {
				slots = append([]byte{h.Slot}, slots...)
			}
		}
		seen := map[byte]bool{}
		for _, slot := range slots {
			if seen[slot] || len(r.ports) == 0 || time.Now().After(until) || len(out.Results) == len(req.Want) {
				continue
			}
			seen[slot] = true
			skip := false
			for kind, h := range req.Hints {
				if h.Group == key && h.Slot == slot && !req.Want[kind] {
					skip = true
				}
			}
			if skip {
				continue
			}
			stage("Identification · emplacement %d", slot)
			name := ""
			for _, cached := range req.Hints {
				if cached.Group == key && cached.Slot == slot {
					name = cached.Name
				}
			}
			if name == "" {
				name = featureName(r.request, slot)
			}
			kind := model(name)
			if kind == "" {
				if name != "" {
					stage("Modèle non pris en charge")
				}
				continue
			}
			out.Hints[kind] = hint{key, name, slot}
			if !req.Want[kind] {
				continue
			}
			stage("%s reconnu · lecture de la batterie", kind)
			if b, ok := readLevel(r.request, slot, name); ok {
				out.Results[kind] = b
				stage("%s · %d %%", kind, b.Percent)
			} else {
				delete(out.Hints, kind)
				stage("%s · pourcentage non disponible", kind)
			}
		}
		r.close()
		writes += r.writes
		replies += r.replies
	}
	if len(out.Results) < len(req.Want) {
		switch {
		case ports == 0:
			out.Error = "Windows n’a autorisé l’ouverture d’aucun canal HID++."
		case writes == 0:
			out.Error = "Les canaux sont ouverts mais les requêtes ne sont pas transmises."
		case replies == 0:
			out.Error = "Aucune réponse HID++. Réveille les appareils, puis réessaie."
		default:
			out.Error = fmt.Sprintf("%d mesure(s) sur %d. Vérifie le détail des échanges USB.", len(out.Results), len(req.Want))
		}
	}
	return out
}
