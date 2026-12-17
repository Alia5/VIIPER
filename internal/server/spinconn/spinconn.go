package spinconn

import (
	"net"
	"runtime"
	"syscall"
	"time"
)

const (
	spinMinRate   = 8100
	spinThreshold = time.Second / spinMinRate
	spinCap       = 250 * time.Microsecond
	spinYield     = 55 * time.Microsecond
	spinFactor    = 2
	gapWeight     = 8
	idleGap       = time.Second
)

type Conn struct {
	net.Conn
	raw         syscall.RawConn
	lastArrival int64
	averageGap  int64
}

func Wrap(conn net.Conn) net.Conn {
	syscallConn, ok := conn.(syscall.Conn)
	if !ok {
		return conn
	}
	raw, err := syscallConn.SyscallConn()
	if err != nil {
		return conn
	}
	return &Conn{
		Conn:       conn,
		raw:        raw,
		averageGap: idleGap.Nanoseconds(),
	}
}

func (c *Conn) Read(p []byte) (int, error) {
	if c.averageGap < spinThreshold.Nanoseconds() {
		deadline := now() + min(c.averageGap*spinFactor, spinCap.Nanoseconds())
		_ = c.raw.Control(func(fd uintptr) {
			nextYield := now() + spinYield.Nanoseconds()
			for spinTime := now(); pending(fd) == 0 && spinTime < deadline; spinTime = now() {
				if spinTime >= nextYield {
					runtime.Gosched()
					nextYield = spinTime + spinYield.Nanoseconds()
				}
			}
		})
	}
	n, err := c.Conn.Read(p)
	arrival := now()
	if c.lastArrival != 0 {
		c.averageGap += (arrival - c.lastArrival - c.averageGap) / gapWeight
	}
	c.lastArrival = arrival
	return n, err
}
