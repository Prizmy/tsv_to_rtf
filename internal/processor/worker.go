package processor

import (
	"context"
	"log"
)

// Worker обрабатывает файлы из канала
type Worker struct {
	proc *Processor
}

// NewWorker создаёт воркер
func NewWorker(proc *Processor) *Worker {
	return &Worker{proc: proc}
}

// Run запускает воркер — читает файлы из канала и обрабатывает
func (w *Worker) Run(ctx context.Context, fileChan <-chan string) {
	for {
		select {
		case <-ctx.Done():
			return
		case path, ok := <-fileChan:
			if !ok {
				return
			}
			if err := w.proc.Process(ctx, path); err != nil {
				log.Printf("[Worker] Ошибка обработки %s: %v", path, err)
			}
		}
	}
}
