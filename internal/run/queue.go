package run

import (
	"encoding/json"
	"os"
	"path/filepath"

	"foreverbattle/internal/proto"
)

type diskQueue struct {
	path  string
	items []proto.Event
}

func loadQueue(dir string) *diskQueue {
	q := &diskQueue{path: filepath.Join(dir, "queue.json")}
	data, err := os.ReadFile(q.path)
	if err != nil {
		return q
	}
	_ = json.Unmarshal(data, &q.items)
	return q
}

func (q *diskQueue) Has(id string) bool {
	if id == "" {
		return false
	}
	for _, item := range q.items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func (q *diskQueue) Add(ev proto.Event) {
	if ev.ID != "" && q.Has(ev.ID) {
		return
	}
	q.items = append(q.items, ev)
	if len(q.items) > 100 {
		q.items = q.items[len(q.items)-100:]
	}
	q.save()
}

func (q *diskQueue) Drop(id string) {
	next := q.items[:0]
	for _, item := range q.items {
		if item.ID != id {
			next = append(next, item)
		}
	}
	q.items = next
	q.save()
}

func (q *diskQueue) save() {
	data, err := json.MarshalIndent(q.items, "", "  ")
	if err != nil {
		return
	}
	tmp := q.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, q.path)
}
