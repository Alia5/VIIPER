package device_test

import (
	"testing"
	"testing/synctest"

	"github.com/Alia5/VIIPER/device"
	"github.com/stretchr/testify/require"
)

func TestOutputCallbackRegistration(t *testing.T) {
	var output device.OutputCallback[int]
	var got []int
	listener := func(state int) { got = append(got, state) }

	output.EmitOutput(0)
	first := output.SetOutputCallback(listener)
	output.EmitOutput(1)
	// Reusing the same function still creates a distinct registration.
	second := output.SetOutputCallback(listener)
	first()
	output.EmitOutput(2)
	second()
	second()
	output.EmitOutput(3)

	output.SetOutputCallback(listener)
	clearNil := output.SetOutputCallback(nil)
	output.EmitOutput(4)
	output.SetOutputCallback(listener)
	clearNil()
	output.EmitOutput(5)
	require.Equal(t, []int{1, 2, 5}, got)
}

func TestOutputCallbackReplacedDuringDelivery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var output device.OutputCallback[int]
		release := make(chan struct{})
		var got []int
		clear := output.SetOutputCallback(func(state int) {
			<-release
			got = append(got, state)
		})
		go output.EmitOutput(1)
		synctest.Wait() // The first callback is still in flight.

		output.SetOutputCallback(func(state int) { got = append(got, state) })
		clear()
		output.EmitOutput(2)
		close(release)
		synctest.Wait()
		require.Equal(t, []int{2, 1}, got)
	})
}
