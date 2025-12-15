package debug

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"time"
)

func PprofMain(f func()) {
	os.MkdirAll("rm/pprof", 0755)

	cpuFile, _ := os.Create("rm/pprof/cpu.pprof")
	pprof.StartCPUProfile(cpuFile)
	defer pprof.StopCPUProfile()

	traceFile, _ := os.Create("rm/pprof/trace.out")
	trace.Start(traceFile)
	defer trace.Stop()

	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)

	now := time.Now()
	f()
	fmt.Printf("took %s\n", time.Since(now))

	gFile, _ := os.Create("rm/pprof/goroutine.txt")
	pprof.Lookup("goroutine").WriteTo(gFile, 2)

	hFile, _ := os.Create("rm/pprof/heap.pprof")
	pprof.Lookup("heap").WriteTo(hFile, 0)

	aFile, _ := os.Create("rm/pprof/allocs.pprof")
	pprof.Lookup("allocs").WriteTo(aFile, 0)

	bFile, _ := os.Create("rm/pprof/block.pprof")
	pprof.Lookup("block").WriteTo(bFile, 0)

	mFile, _ := os.Create("rm/pprof/mutex.pprof")
	pprof.Lookup("mutex").WriteTo(mFile, 0)
}
