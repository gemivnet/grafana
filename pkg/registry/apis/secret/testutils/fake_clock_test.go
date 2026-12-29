package testutils

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFakeClockConcurrentReadAndAdvance(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		clock := NewFakeClock()
		start := clock.Now()
		var observed time.Time
		go func() { observed = clock.Now() }()
		clock.AdvanceBy(time.Minute)
		synctest.Wait()

		require.True(t, observed.Equal(start) || observed.Equal(start.Add(time.Minute)))
		require.Equal(t, start.Add(time.Minute), clock.Now())
	})
}
