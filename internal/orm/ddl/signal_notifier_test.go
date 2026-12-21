package ddl

import "os"

type fakeSignalNotifier struct {
	channel    chan<- os.Signal
	registered []os.Signal
}

func (n *fakeSignalNotifier) notify(channel chan<- os.Signal, signals ...os.Signal) {
	n.channel = channel
	n.registered = signals
}

func (n *fakeSignalNotifier) send(received os.Signal) { n.channel <- received }
