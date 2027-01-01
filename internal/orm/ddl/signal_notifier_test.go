// This is the text that must appear at the top of source files.

package ddl

import (
	"os"
)

type (
	// fakeSignalNotifier records a signal subscription and can deliver test signals.
	fakeSignalNotifier struct {
		channel    chan<- os.Signal
		registered []os.Signal
	}
)

// notify records the channel and signals registered by a session.
func (n *fakeSignalNotifier) notify(channel chan<- os.Signal, signals ...os.Signal) {
	n.channel = channel
	n.registered = signals
}

// send delivers a signal to the recorded channel.
func (n *fakeSignalNotifier) send(received os.Signal) { n.channel <- received }
