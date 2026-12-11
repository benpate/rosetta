package channel

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/benpate/derp"
	"github.com/stretchr/testify/require"
)

// plantedSecret is a panic value that must never reach a reported error
const plantedSecret = "planted-secret"

// captureReporter sends every reported error to a channel, so a test can wait for one
type captureReporter struct {
	errors chan error
}

// Report implements the derp.Reporter interface
func (reporter captureReporter) Report(err error) {
	reporter.errors <- err
}

// captureReports replaces derp's reporters for the length of the test, and returns the reported errors
func captureReports(t *testing.T) <-chan error {

	t.Helper()

	previous := derp.Reporters()
	reporter := captureReporter{errors: make(chan error, 16)}
	derp.SetReporters(reporter)

	t.Cleanup(func() {
		derp.SetReporters(previous...)
	})

	return reporter.errors
}

// requireRecoveredPanic waits for one reported panic, and checks that it names the location but not the value
func requireRecoveredPanic(t *testing.T, reports <-chan error, location string) {

	t.Helper()

	select {

	case err := <-reports:
		require.Equal(t, location, derp.Location(err))

		encoded, marshalErr := json.Marshal(err)
		require.NoError(t, marshalErr)
		require.NotContains(t, string(encoded), plantedSecret)

	case <-time.After(5 * time.Second):
		require.Fail(t, "No panic was reported", location)
	}
}

// TestClosedChannel confirms that closedChannel returns a channel that is empty and closed
func TestClosedChannel(t *testing.T) {

	value, ok := <-closedChannel[int]()
	require.Zero(t, value)
	require.False(t, ok)
}

// TestCloseQuietly confirms that closeQuietly tolerates a nil channel and one that is already closed
func TestCloseQuietly(t *testing.T) {

	require.NotPanics(t, func() { closeQuietly[int](nil) })

	channel := make(chan int)
	closeQuietly(channel)
	require.NotPanics(t, func() { closeQuietly(channel) })

	_, ok := <-channel
	require.False(t, ok)
}

// TestRecoverPanic confirms that recoverPanic stops a panic and reports it by type, never by value
func TestRecoverPanic(t *testing.T) {

	reports := captureReports(t)

	require.NotPanics(t, func() {
		defer recoverPanic("channel.TestRecoverPanic")
		panic(plantedSecret)
	})

	requireRecoveredPanic(t, reports, "channel.TestRecoverPanic")
}
