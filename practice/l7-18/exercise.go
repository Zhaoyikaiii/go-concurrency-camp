// L7-18 限时排空任务处理器
package exercise

import "context"

type Processor struct{}

func NewProcessor() *Processor {
	panic("TODO: NewProcessor")
}

func (p *Processor) Submit(job func(context.Context)) bool {
	panic("TODO: Submit")
}

func (p *Processor) Shutdown(ctx context.Context) error {
	panic("TODO: Shutdown")
}
