package ui

import (
	"context"
	"sync"

	"github.com/GoutamK2024/yaaa/harness/chat"
)

type turnResult struct {
	result chat.ControlResult
	err    error
}

type selectionReply struct {
	choice string
	ok     bool
}

type selectionRequest struct {
	title   string
	options []string
	current int
	reply   chan selectionReply
}

type event struct {
	message   *chat.Message
	turn      *turnResult
	selectReq *selectionRequest
}

type EventQueue struct {
	events    chan event
	done      chan struct{}
	closeOnce sync.Once
}

func NewEventQueue(capacity int) *EventQueue {
	if capacity < 1 {
		capacity = 1
	}
	return &EventQueue{
		events: make(chan event, capacity),
		done:   make(chan struct{}),
	}
}

func (q *EventQueue) push(ev event) bool {
	select {
	case q.events <- ev:
		return true
	case <-q.done:
		return false
	}
}

func (q *EventQueue) Emit(m chat.Message) {
	q.push(event{message: &m})
}

func (q *EventQueue) pushTurnDone(result chat.ControlResult, err error) {
	q.push(event{turn: &turnResult{result: result, err: err}})
}

func (q *EventQueue) requestSelection(ctx context.Context, title string, options []string, current int) (string, bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req := &selectionRequest{
		title:   title,
		options: append([]string(nil), options...),
		current: current,
		reply:   make(chan selectionReply, 1),
	}
	if !q.push(event{selectReq: req}) {
		return "", false, context.Canceled
	}
	select {
	case rep := <-req.reply:
		return rep.choice, rep.ok, nil
	case <-ctx.Done():
		return "", false, ctx.Err()
	case <-q.done:
		return "", false, context.Canceled
	}
}

func (q *EventQueue) Close() {
	q.closeOnce.Do(func() {
		close(q.done)
	})
}
