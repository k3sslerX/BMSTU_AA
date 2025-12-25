package primenum

import (
	"bufio"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"syscall"
	"time"
)

func init() {
	debug.SetGCPercent(-1)
}

func getThreadCPUTime() (userTime, sysTime time.Duration, err error) {
	var rusage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &rusage); err != nil {
		return 0, 0, err
	}
	userTime = time.Duration(rusage.Utime.Nano()) * time.Nanosecond
	sysTime = time.Duration(rusage.Stime.Nano()) * time.Nanosecond
	return userTime, sysTime, nil
}

func MeasureData(file string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	f, err := os.OpenFile(file, os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	writer := bufio.NewWriter(f)
	n := 1000

	for i := -70; i <= 50; i++ {
		totalRec := 0
		totalNonRec := 0
		for j := 0; j < n; j++ {
			userStart, sysStart, _ := getThreadCPUTime()

			_ = CheckNumRec(i)

			userEnd, sysEnd, _ := getThreadCPUTime()
			totalRec += int(userEnd-userStart) + int(sysEnd-sysStart)
			userStart, sysStart, _ = getThreadCPUTime()

			_ = CheckNumNonRec(i)

			userEnd, sysEnd, _ = getThreadCPUTime()
			totalNonRec += int(userEnd-userStart) + int(sysEnd-sysStart)
		}
		_, _ = writer.WriteString(strconv.Itoa(i) + "|" + strconv.Itoa(totalRec/n) + "|" + strconv.Itoa(totalNonRec/n) + "\n")
	}
	err = writer.Flush()
	return err
}

func SingleMeasure(n, k int, mode string, writer bufio.Writer) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var funcMode func(int) bool
	if mode == "REC" {
		funcMode = CheckNumRec
	} else {
		funcMode = CheckNumNonRec
	}
	for i := 0; i < k; i++ {
		userStart, sysStart, _ := getThreadCPUTime()

		_ = funcMode(n)

		userEnd, sysEnd, _ := getThreadCPUTime()
		totalTime := int(userEnd-userStart) + int(sysEnd-sysStart)

		_, _ = writer.WriteString(strconv.Itoa(i) + "|" + strconv.Itoa(totalTime) + "\n")
	}
	err := writer.Flush()
	return err
}
