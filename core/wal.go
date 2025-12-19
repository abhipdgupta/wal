package core

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const (
	segmentPrefix      = "segment-"
	bufferSize         = 4096
	defaultSegmentSize = 1024 * 1024 * 10 // 10 MB
	flushInterval      = 5000             // in milliseconds
	fsyncInterval      = 10000
)

type Wal struct {
	directory      string
	currentSegment int64
	segmentSize    int64
	buffer         *bufio.Writer
	activeSegment  *os.File
}

var _ fmt.Stringer = (*Wal)(nil)

func (w *Wal) String() string {
	if w == nil {
		return "Wal<nil>"
	}

	type walView struct {
		Directory      string `json:"directory"`
		CurrentSegment int64  `json:"currentSegment"`
		SegmentSize    int64  `json:"segmentSize"`
		HasBuffer      bool   `json:"hasBuffer"`
		HasActiveFile  bool   `json:"hasActiveSegment"`
	}

	view := walView{
		Directory:      w.directory,
		CurrentSegment: w.currentSegment,
		SegmentSize:    w.segmentSize,
		HasBuffer:      w.buffer != nil,
		HasActiveFile:  w.activeSegment != nil,
	}

	b, err := json.Marshal(view)
	if err != nil {
		return fmt.Sprintf("Wal<error: %v>", err)
	}

	return string(b)
}

func NewWal() (*Wal, error) {
	w := &Wal{
		directory:      "logs",
		currentSegment: 0,
		segmentSize:    defaultSegmentSize,
		activeSegment:  nil,
		buffer:         nil,
	}

	_, err := os.Stat(w.directory)
	if os.IsNotExist(err) {
		err = os.Mkdir(w.directory, 0755)
		if err != nil {
			return nil, err
		}
	}
	segmentPath := fmt.Sprintf("%s/%s%.3d.log", w.directory, segmentPrefix, w.currentSegment)
	activeSegment, err := os.OpenFile(segmentPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	w.activeSegment = activeSegment
	w.buffer = bufio.NewWriterSize(w.activeSegment, bufferSize)

	go startFlushRoutine(w)
	go startFsyncRoutine(w)

	return w, nil
}

func startFlushRoutine(w *Wal) {
	c := time.Tick(flushInterval * time.Millisecond)
	for next := range c {
		if w.buffer == nil {
			continue
		}
		err := w.buffer.Flush()
		if err != nil {
			fmt.Printf("Error flushing WAL buffer: %v\n", err)
		}
		fmt.Printf("%v: Flush WAL buffer \n", next)
	}
}

func startFsyncRoutine(w *Wal) {

	c := time.Tick(fsyncInterval * time.Millisecond)
	for next := range c {
		if w.activeSegment == nil {
			continue
		}
		err := w.activeSegment.Sync()
		if err != nil {
			fmt.Printf("Error syncing WAL active segment: %v\n", err)
		}
		fmt.Printf("%v: Sync WAL active segment \n", next)
	}
}

func (w *Wal) GetBuffer() *bufio.Writer {
	return w.buffer
}
