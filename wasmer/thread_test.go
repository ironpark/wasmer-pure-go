package wasmer

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPinSymbol(t *testing.T) {
	if !pinnable() {
		t.Skip("C calls can't be pinned on this platform")
	}
	startPinnedThread()

	nested := currentThreadID
	var fn func(int) (uint64, int)
	fn = func(n int) (uint64, int) {
		if n < 0 {
			panic("negative")
		}
		// A call made on the pinned thread, as host functions make them,
		// is made directly.
		return nested(), n * 2
	}
	pinSymbol(symbol{fptr: &fn})
	pinSymbol(symbol{fptr: &nested})

	var wg sync.WaitGroup
	for i := range 64 {
		wg.Go(func() {
			tid, n := fn(i)
			require.Equal(t, pinnedTID, tid)
			require.Equal(t, i*2, n)
		})
	}
	wg.Wait()
	require.PanicsWithValue(t, "negative", func() { fn(-1) })
	_, n := fn(1)
	require.Equal(t, 2, n)
}
