package md5

import (
	"encoding/binary"
	"math"
)

var A [4]byte
var B [4]byte
var C [4]byte
var D [4]byte
var T [256]byte

func preprocess() {
	// var i1, i2, i3, i4 uint8
	// i1, i2, i3, i4 = 1, 137, 254, 118
	// for i := range 4 {
	// 	A[i], B[i], C[i], D[i] = i1, i2, i3, i4
	// 	i1 = (((i1 >> 4) + 2) << 4) | ((i1 & 15) + 2)
	// 	i2 = (((i2 >> 4) + 2) << 4) | ((i2 & 15) + 2)
	// 	i3 = (((i3 >> 4) - 2) << 4) | ((i3 & 15) - 2)
	// 	i4 = (((i4 >> 4) - 2) << 4) | ((i4 & 15) - 2)
	// }
	A = [4]byte{0x1, 0x23, 0x45, 0x67}
	B = [4]byte{0x89, 0xAB, 0xCD, 0xEF}
	C = [4]byte{0xFE, 0xDC, 0xBA, 0x98}
	D = [4]byte{0x76, 0x54, 0x32, 0x10}
	for i := range 64 {
		angle := float64(i + 1)
		sinval := math.Sin(angle)
		abssinval := math.Abs(sinval)
		scaleval := abssinval * (1 << 32)
		floorval := math.Floor(scaleval)
		ival := uint32(floorval)
		out := make([]byte, 4)
		binary.LittleEndian.PutUint32(out, uint32(ival))
		for j := range 4 {
			T[i*4+j] = out[j]
		}
	}
}
func apply_padding(text []byte) []byte {
	length := len(text)
	// no. of bits % 512 == 0
	// no. of bytes % 64 == 0
	length_in_bytes := make([]byte,8)
	binary.LittleEndian.PutUint64(length_in_bytes,uint64(length)*8)
	rem := (64 - (length+len(length_in_bytes))%64)
	set := byte(1)
	for ; rem > 0; rem-- {
		var bt byte
		bt = 0
		if set == 1 {
			bt++
			bt <<= 7
			set = 0
		}
		text = append(text, bt)
	}
	text = append(text, length_in_bytes...)
	return text
}

func add_mod_byte(a1, a2 [4]byte) [4]byte {
	// 1. Convert 4-byte slices to uint32, then cast to uint64
	a, b := make([]byte, 4), make([]byte, 4)
	for i := range 4 {
		a[i], b[i] = a1[i], a2[i]
	}
	valA := uint64(binary.LittleEndian.Uint32(a))
	valB := uint64(binary.LittleEndian.Uint32(b))

	// 2. Add as uint64
	sum := valA + valB

	// 3. Take the lower 32 bits (modulo 2^32) and write back to 4 bytes
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out, uint32(sum))
	return [4]byte(out)
}

func clshift_32bit(word [4]byte, shift byte) [4]byte {
	a := make([]byte, 4)
	for i := 0; i < 4; i++ {
		a[i] = word[i]
	}
	val := binary.LittleEndian.Uint32(a)
	ls := 32 - shift
	lowbits := ((math.MaxUint32) >> shift) & val
	highbits := lowbits ^ val
	nval := (lowbits << shift) | (highbits >> ls)
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out, uint32(nval))
	return [4]byte(out)
}

func gF(b, c, d [4]byte) [4]byte {
	b1, b2, b3 := make([]byte, 4), make([]byte, 4), make([]byte, 4)
	for i := 0; i < 4; i++ {
		b1[i], b2[i], b3[i] = b[i], c[i], d[i]
	}
	valB := binary.LittleEndian.Uint32(b1)
	valC := binary.LittleEndian.Uint32(b2)
	valD := binary.LittleEndian.Uint32(b3)
	valg := (valB & valC) | ((^valB) & valD)
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out, uint32(valg))
	return [4]byte(out)
}

func gG(b, c, d [4]byte) [4]byte {
	b1, b2, b3 := make([]byte, 4), make([]byte, 4), make([]byte, 4)
	for i := 0; i < 4; i++ {
		b1[i], b2[i], b3[i] = b[i], c[i], d[i]
	}
	valB := binary.LittleEndian.Uint32(b1)
	valC := binary.LittleEndian.Uint32(b2)
	valD := binary.LittleEndian.Uint32(b3)
	valg := (valB & valD) | ((^valD) & valC)
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out, uint32(valg))
	return [4]byte(out)
}

func gH(b, c, d [4]byte) [4]byte {
	b1, b2, b3 := make([]byte, 4), make([]byte, 4), make([]byte, 4)
	for i := 0; i < 4; i++ {
		b1[i], b2[i], b3[i] = b[i], c[i], d[i]
	}
	valB := binary.LittleEndian.Uint32(b1)
	valC := binary.LittleEndian.Uint32(b2)
	valD := binary.LittleEndian.Uint32(b3)
	valg := valB ^ valC ^ valD
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out, uint32(valg))
	return [4]byte(out)
}

func gI(b, c, d [4]byte) [4]byte {
	b1, b2, b3 := make([]byte, 4), make([]byte, 4), make([]byte, 4)
	for i := 0; i < 4; i++ {
		b1[i], b2[i], b3[i] = b[i], c[i], d[i]
	}
	valB := binary.LittleEndian.Uint32(b1)
	valC := binary.LittleEndian.Uint32(b2)
	valD := binary.LittleEndian.Uint32(b3)
	valg := valC ^ (valB | (^valD))
	out := make([]byte, 4)
	binary.LittleEndian.PutUint32(out, uint32(valg))
	return [4]byte(out)
}

func chain(a, b, c, d [4]byte, t, x [64]byte,
	g func([4]byte, [4]byte, [4]byte) [4]byte,
	shifts [4]byte) ([4]byte, [4]byte, [4]byte, [4]byte) {
	for i := range 16 {
		gb := g(b, c, d)
		gb = add_mod_byte(gb, a)
		gb = add_mod_byte(gb, [4]byte(x[i*4:i*4+4]))
		gb = add_mod_byte(gb, [4]byte(t[i*4:i*4+4]))
		gb = clshift_32bit(gb, shifts[i%4])
		gb = add_mod_byte(gb, b)
		a, b, c, d = d, gb, b, c
	}
	return a, b, c, d
}

func shuffle(bytes [64]byte, a, b int) [64]byte {
	var nbytes [64]byte
	for i := range 16 {
		k := (a + b*i) % 16
		for j := range 4 {
			nbytes[i*4+j] = bytes[k*4+j]
		}

	}
	return nbytes
}

func one_round(plaintext [64]byte, key [16]byte) [16]byte {
	a, b, c, d := [4]byte(key[0:4]), [4]byte(key[4:8]), [4]byte(key[8:12]), [4]byte(key[12:16])
	a, b, c, d = chain(a, b, c, d, [64]byte(T[0:64]), plaintext, gF, [4]byte{7, 12, 17, 22})
	a, b, c, d = chain(a, b, c, d, [64]byte(T[64:128]), shuffle(plaintext, 1, 5), gG, [4]byte{5, 9, 14, 20})
	a, b, c, d = chain(a, b, c, d, [64]byte(T[128:192]), shuffle(plaintext, 5, 3), gH, [4]byte{4, 11, 16, 23})
	a, b, c, d = chain(a, b, c, d, [64]byte(T[192:256]), shuffle(plaintext, 0,7), gI, [4]byte{6, 10, 15, 21})
	a = add_mod_byte(a, [4]byte(key[0:4]))
	b = add_mod_byte(b, [4]byte(key[4:8]))
	c = add_mod_byte(c, [4]byte(key[8:12]))
	d = add_mod_byte(d, [4]byte(key[12:16]))
	var nextkey [16]byte
	for i := range 4 {
		nextkey[i], nextkey[i+4], nextkey[i+8], nextkey[i+12] = a[i], b[i], c[i], d[i]
	}
	return nextkey
}

func MD5(plaintext []byte) [16]byte {
	preprocess()
	padded_plaintext := apply_padding(plaintext)
	var IV [16]byte
	for i := range 4 {
		IV[i], IV[i+4], IV[i+8], IV[i+12] = A[i], B[i], C[i], D[i]
	}
	for i := 0; i < len(padded_plaintext); i += 64 {
		IV = one_round([64]byte(padded_plaintext[i:i+64]), IV)
	}
	return IV
}


