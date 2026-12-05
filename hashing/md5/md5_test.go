package md5

import (
	stdmd5 "crypto/md5"
	"math/rand/v2"
	"testing"
)

func TestMD5Sample(t *testing.T) {
	got := MD5([]byte("hello world"))
	want := stdmd5.Sum([]byte("hello world"))
	if got != want {
		t.Fatalf("got %x, want %x", got, want)
	}

}

func TestMD5Randomized(t *testing.T) {
	// Include edge-case lengths around 55/56/64/128-byte block boundaries
	edgeSizes := []int{0, 1, 55, 56, 57, 63, 64, 65, 119, 120, 128}
	for _, n := range edgeSizes {
		buf := make([]byte, n)
		for i := range buf {
			buf[i] = byte(rand.Uint32N(256))
		}
		got := MD5(buf)
		want := stdmd5.Sum(buf)
		if got != want {
			t.Fatalf("size %d: got %x, want %x", n, got, want)
		}
	}

	// Randomized sizes up to 100 KB, pre-allocated per iteration
	for iter := range 1000 {
		size := rand.IntN(100_000) + 1
		buf := make([]byte, size)
		for i := range buf {
			buf[i] = byte(rand.Uint32N(256))
		}

		got := MD5(buf)
		want := stdmd5.Sum(buf)
		if got != want {
			t.Fatalf("iter %d (size %d): got %x, want %x", iter, size, got, want)
		}
	}
}

func benchSuite(b *testing.B, size int, fn func([]byte) [16]byte) {
	buf := make([]byte, size)
	for i := range buf {
		buf[i] = byte(i * 31)
	}
	b.SetBytes(int64(len(buf)))
	b.ReportAllocs()
	b.ResetTimer()

	for b.Loop() {
		_ = fn(buf)
	}
}

func BenchmarkCustomMD5_64B(b *testing.B)  { benchSuite(b, 64, MD5) }
func BenchmarkStdMD5_64B(b *testing.B)     { benchSuite(b, 64, stdmd5.Sum) }
func BenchmarkCustomMD5_1KB(b *testing.B)  { benchSuite(b, 1024, MD5) }
func BenchmarkStdMD5_1KB(b *testing.B)     { benchSuite(b, 1024, stdmd5.Sum) }
func BenchmarkCustomMD5_64KB(b *testing.B) { benchSuite(b, 65536, MD5) }
func BenchmarkStdMD5_64KB(b *testing.B) { benchSuite(b, 65536, stdmd5.Sum) }