package matrix

import (
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

const measurementsCount = 100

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

	Ns := []int{2, 4, 5, 6, 10, 11, 15, 20, 25, 26, 50, 51, 100, 101, 150, 151, 199, 200}
	for n := 0; n < len(Ns); n++ {
		totalUserStd, totalSysStd := 0, 0
		totalUserWin, totalSysWin := 0, 0
		totalUserWinOpt, totalSysWinOpt := 0, 0
		for i := 0; i < measurementsCount; i++ {
			matrA := generateMatrix(Ns[n])
			matrB := generateMatrix(Ns[n])

			userStart, sysStart, _ := getThreadCPUTime()

			_, _ = Multiply(matrA, matrB)

			userEnd, sysEnd, _ := getThreadCPUTime()

			totalUserStd += int(userEnd) - int(userStart)
			totalSysStd += int(sysEnd) - int(sysStart)

			userStart, sysStart, _ = getThreadCPUTime()

			_, _ = WindogradMultiply(matrA, matrB)

			userEnd, sysEnd, _ = getThreadCPUTime()

			totalUserWin += int(userEnd) - int(userStart)
			totalSysWin += int(sysEnd) - int(sysStart)

			userStart, sysStart, _ = getThreadCPUTime()

			_, _ = WindogradOptimizedMultiply(matrA, matrB)

			userEnd, sysEnd, _ = getThreadCPUTime()

			totalUserWinOpt += int(userEnd) - int(userStart)
			totalSysWinOpt += int(sysEnd) - int(sysStart)
		}

		avgStd := (totalUserStd + totalSysStd) / measurementsCount
		avgWin := (totalUserWin + totalSysWin) / measurementsCount
		avgWinOpt := (totalUserWinOpt + totalSysWin) / measurementsCount

		f.WriteString(strconv.Itoa(Ns[n]) + "|" + strconv.Itoa(avgStd) + "|" + strconv.Itoa(avgWin) + "|" + strconv.Itoa(avgWinOpt) + "\n")
	}

	return nil
}

func generateMatrix(n int) *Matrix {
	matr := Alloc(n, n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			matr.Matrix[i][j] = rand.Int()
		}
	}
	return matr
}
