package password

import (
	"encoding/binary"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	rngBufferSize               = 4096
	bcryptUseSystemPreferredRNG = 0x00000002
)

var bcryptGenRandom = windows.NewLazySystemDLL("bcrypt.dll").NewProc("BCryptGenRandom")

type rng struct {
	buf []byte
	pos int
}

func newRNG() *rng {
	return &rng{buf: make([]byte, rngBufferSize), pos: rngBufferSize}
}

func (r *rng) uint32() (uint32, error) {
	if r.pos+4 > len(r.buf) {
		if err := randomBytes(r.buf); err != nil {
			return 0, err
		}
		r.pos = 0
	}
	randomWord := binary.LittleEndian.Uint32(r.buf[r.pos:])
	r.pos += 4
	return randomWord, nil
}

func randomBytes(buf []byte) error {
	status, _, _ := bcryptGenRandom.Call(
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		bcryptUseSystemPreferredRNG,
	)
	if status != 0 {
		return fmt.Errorf("échec de BCryptGenRandom (NTSTATUS 0x%08X)", uint32(status))
	}
	return nil
}

func randomIndex(r *rng, n int) (int, error) {
	limit := ^uint32(0) - (^uint32(0) % uint32(n))
	for {
		randomWord, err := r.uint32()
		if err != nil {
			return 0, err
		}
		if randomWord < limit {
			return int(randomWord % uint32(n)), nil
		}
	}
}
