package archivewriter

type leaseGuard struct {
	release func()
	armed   bool
}

func newLeaseGuard(release func()) *leaseGuard { return &leaseGuard{release: release} }
func (g *leaseGuard) Arm()                     { g.armed = true }
func (g *leaseGuard) Release() {
	if g.armed {
		g.release()
	}
}
