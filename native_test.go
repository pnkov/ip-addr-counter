package main

import (
	"bufio"
	"encoding/binary"
	"log"
	"net"
	"os"
	"testing"
)

func BenchmarkNative(b *testing.B) {
	file, err := os.Open("<file name>")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	set := map[uint32]bool{}

	//b.N = <file lines>
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !scanner.Scan() {
			b.Fatal("no scan")
		}
		addr := scanner.Text()
		ip := net.ParseIP(addr).To4()
		num := binary.LittleEndian.Uint32(ip)

		set[num] = true
	}
	b.StopTimer()

	if err := scanner.Err(); err != nil {
		b.Fatal(err)
	}

	_ = len(set)

	//if uniq != <unique addresses> {
	//	b.Fatalf("uniq is %d", uniq)
	//}
}
