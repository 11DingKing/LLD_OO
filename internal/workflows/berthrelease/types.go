package berthrelease

type State struct {
	Status  string
	Owner   string
	Version int64
	History []string
}
