package tray

type Update struct {
	AvailableVersion chan string
	ShowDialog       chan struct{}
	Start            func() (updatingTo string, err error)
	RestartViiper    chan struct{}
}
