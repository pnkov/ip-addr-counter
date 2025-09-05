package main

import (
	"bufio"
	"encoding/binary"
	"log"
	"net"
	"os"
	"testing"
)

func BenchmarkBitArray(b *testing.B) {
	file, err := os.Open("<file name>")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	arr := NewBitArray()
	uniq := 0

	//b.N = <file lines>
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !scanner.Scan() {
			b.Fatal("no scan")
		}
		addr := scanner.Text()
		ip := net.ParseIP(addr).To4()
		num := binary.LittleEndian.Uint32(ip)

		if !arr.Get(num) {
			arr.Set(num)
			uniq++
		}
	}
	b.StopTimer()

	if err := scanner.Err(); err != nil {
		b.Fatal(err)
	}

	//if uniq != <unique addresses> {
	//	b.Fatalf("uniq is %d", uniq)
	//}
}
