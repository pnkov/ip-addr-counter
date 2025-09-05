package main

type BitArray struct {
	blocks []uint32
}

func NewBitArray() *BitArray {
	return &BitArray{
		blocks: make([]uint32, 134217728), // 2^32/32
	}
}

func (b *BitArray) Set(num uint32) {
	b.blocks[num/32] |= 1 << (num % 32)
}

func (b *BitArray) Get(num uint32) bool {
	m := b.blocks[num/32] & (1 << (num % 32))
	return m > 0
}
