package msgpack_test

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
)

func array32Prefix(n uint32) []byte {
	b := make([]byte, 5)
	b[0] = 0xdd
	binary.BigEndian.PutUint32(b[1:], n)
	return b
}

func TestDecodeSliceValueAllocLimit(t *testing.T) {
	const n = uint32(2_000_000)
	payload := array32Prefix(n)

	var dst []int
	err := msgpack.Unmarshal(payload, &dst)
	require.Error(t, err)
	require.True(t, cap(dst) < 1_500_000, "cap=%d exceeds sliceAllocLimit", cap(dst))

	dec := msgpack.NewDecoder(bytes.NewReader(payload))
	dec.DisableAllocLimit(true)
	var dstOptIn []int
	err = dec.Decode(&dstOptIn)
	require.Error(t, err)
	require.True(t, cap(dstOptIn) >= int(n), "opt-in cap=%d is below n=%d", cap(dstOptIn), n)
}

func TestDecodeInterfaceSliceAllocLimit(t *testing.T) {
	const n = uint32(4_000_000)
	payload := append(array32Prefix(n), 0xc0) // one nil, then truncated

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	var result interface{}
	err := msgpack.Unmarshal(payload, &result)

	runtime.ReadMemStats(&after)
	require.Error(t, err)
	allocated := after.TotalAlloc - before.TotalAlloc
	require.True(t, allocated < 32<<20,
		"decoding a %d-element array header allocated %d bytes", n, allocated)
}
