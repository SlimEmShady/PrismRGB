package agent

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

type propertyKey struct {
	Guid  syscall.GUID
	Index uint32
}

var percentKey = propertyKey{syscall.GUID{Data1: 0x104ea319, Data2: 0x6ee2, Data3: 0x4701, Data4: [8]byte{0xbd, 0x47, 0x8d, 0xdb, 0xf4, 0x25, 0xbb, 0xe5}}, 2}
var friendlyKey = propertyKey{syscall.GUID{Data1: 0xa45c254e, Data2: 0xdf1c, Data3: 0x4efd, Data4: [8]byte{0x80, 0x20, 0x67, 0xd1, 0x46, 0xa8, 0x50, 0xe0}}, 14}

// Read the OS property cache. No active radio queries or shell commands.
func readWindowsLevels() (map[string]Battery, error) {
	var n uint32
	rc, _, _ := cfgMgr.NewProc("CM_Get_Device_ID_List_SizeW").Call(uintptr(unsafe.Pointer(&n)), 0, 0x100)
	if rc != 0 || n < 2 || n > 8<<20 {
		return nil, fmt.Errorf("list size %d", rc)
	}
	ids := make([]uint16, n)
	rc, _, _ = cfgMgr.NewProc("CM_Get_Device_ID_ListW").Call(0, uintptr(unsafe.Pointer(&ids[0])), uintptr(n), 0x100)
	if rc != 0 {
		return nil, fmt.Errorf("list %d", rc)
	}
	levels := map[string]Battery{}
	locate := cfgMgr.NewProc("CM_Locate_DevNodeW")
	prop := cfgMgr.NewProc("CM_Get_DevNode_PropertyW")
	for len(ids) > 1 && ids[0] != 0 {
		i := 0
		for i < len(ids) && ids[i] != 0 {
			i++
		}
		if i == len(ids) {
			break
		}
		inst := ids[:i+1]
		ids = ids[i+1:]
		var node, typ, value uint32
		rc, _, _ = locate.Call(uintptr(unsafe.Pointer(&node)), uintptr(unsafe.Pointer(&inst[0])), 0)
		if rc != 0 {
			continue
		}
		size := uint32(4)
		rc, _, _ = prop.Call(uintptr(node), uintptr(unsafe.Pointer(&percentKey)), uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&size)), 0)
		if rc != 0 || value > 100 || !(typ == 3 || typ == 5 || typ == 7) {
			continue
		}
		var label [512]uint16
		name := ""
		for _, pid := range []uint32{14, 2} {
			key := friendlyKey
			key.Index = pid
			size = 1024
			rc, _, _ = prop.Call(uintptr(node), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&label[0])), uintptr(unsafe.Pointer(&size)), 0)
			if rc == 0 && typ == 18 {
				name = syscall.UTF16ToString(label[:])
				if name != "" {
					break
				}
			}
		}
		if name == "" {
			name = "Appareil Windows"
		}
		levels[id(syscall.UTF16ToString(inst))] = Battery{Name: name, Percent: int(value), At: time.Now().UnixMilli()}
	}
	return levels, nil
}
