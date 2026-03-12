package main

import (
	"os"
	"time"

	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

func main() {
	for {
		time.Sleep(time.Second * 5)
		v, _ := mem.VirtualMemory()

		if v.UsedPercent < 92 {
			connections, _ := net.Connections("tcp")
			for _, c := range connections {
				switch {
				case c.Laddr.Port == 3000 || c.Laddr.Port <= 3001:
					{

						p, _ := os.FindProcess(int(c.Pid))
						p.Kill()
					}
				case c.Laddr.Port >= 8080 && c.Laddr.Port <= 8090:
					{

						p, _ := os.FindProcess(int(c.Pid))
						p.Kill()
					}
				}
			}
		}
	}

}
