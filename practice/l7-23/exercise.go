// L7-23 把 MapReduce 任务分给进程
package exercise

import "time"

type Lease struct{ Task, Attempt int }

type Coordinator struct{}

func NewCoordinator(tasks int, ttl time.Duration) *Coordinator {
	panic("TODO: NewCoordinator")
}

func (c *Coordinator) Assign(now time.Time) (Lease, bool) {
	panic("TODO: Assign")
}

func (c *Coordinator) Finish(lease Lease) bool {
	panic("TODO: Finish")
}
