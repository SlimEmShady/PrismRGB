package agent

import (
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// PROCESS_MEMORY_COUNTERS (Windows x64). Read the current agent only.
type memoryCounters struct {
	Size, Faults     uint32
	Peak, WorkingSet uintptr
	Quotas           [6]uintptr
}

var processMemory = kernel.NewProc("K32GetProcessMemoryInfo")

var samples struct {
	sync.Mutex
	at    time.Time
	cpu   time.Duration
	usage *processUsage
}

func duration(ft syscall.Filetime) time.Duration {
	return time.Duration(uint64(ft.HighDateTime)<<32|uint64(ft.LowDateTime)) * 100
}

// Sampling is demand-driven. No extra timer, subprocess or working set
// query when the desktop is closed. Report CPU as a share of the machine.
func agentUsage() *processUsage {
	samples.Lock()
	defer samples.Unlock()
	now := time.Now()
	elapsed := now.Sub(samples.at)
	if elapsed < time.Second {
		return samples.usage
	}
	proc, err := syscall.GetCurrentProcess()
	if err != nil {
		return nil
	}
	var born, exit, system, userTime syscall.Filetime
	if syscall.GetProcessTimes(proc, &born, &exit, &system, &userTime) != nil {
		return nil
	}
	cpu := duration(system) + duration(userTime)
	var mem memoryCounters
	mem.Size = uint32(unsafe.Sizeof(mem))
	if ok, _, _ := processMemory.Call(uintptr(proc), uintptr(unsafe.Pointer(&mem)), uintptr(mem.Size)); ok == 0 {
		return nil
	}
	if !samples.at.IsZero() {
		samples.usage = &processUsage{CPU: 100 * float64(cpu-samples.cpu) / float64(elapsed) / float64(runtime.NumCPU()), WorkingSet: uint64(mem.WorkingSet)}
	}
	samples.at, samples.cpu = now, cpu
	return samples.usage
}
