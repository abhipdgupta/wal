package core

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	segmentPrefix      = "segment-"
	logNameSuffix      = ".log"
	bufferSize         = 1024 * 64  // 64kb
	defaultSegmentSize = 1024 * 100 // 100kb
	flushInterval      = 500        // in milliseconds
	fsyncInterval      = 10000
)

type Wal struct {
	directory      string
	currentSegment uint64
	segmentSize    uint64
	lsn            uint64
	buffer         *bufio.Writer
	activeSegment  *os.File

	mu sync.Mutex
}

type ActionType uint8 //8bits range 0-255

const (
	ActionPut    ActionType = iota // 0 ---> ...000
	ActionUpdate                   // 1 ---> ...001
	ActionDelete                   // 2 ---> ...010
)

type LogEntry struct {
	Action ActionType
	Key    string
	Value  string
}

var _ fmt.Stringer = (*Wal)(nil)

func (w *Wal) String() string {
	if w == nil {
		return "Wal<nil>"
	}

	type walView struct {
		Directory      string `json:"directory"`
		CurrentSegment uint64 `json:"currentSegment"`
		SegmentSize    uint64 `json:"segmentSize"`
		CurrentLSN     uint64 `json:"currentLSN"`
		HasBuffer      bool   `json:"hasBuffer"`
		HasActiveFile  bool   `json:"hasActiveSegment"`
	}

	view := walView{
		Directory:      w.directory,
		CurrentSegment: w.currentSegment,
		SegmentSize:    w.segmentSize,
		HasBuffer:      w.buffer != nil,
		HasActiveFile:  w.activeSegment != nil,
		CurrentLSN:     w.lsn,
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
		lsn:            0,
	}

	_, err := os.Stat(w.directory)
	if os.IsNotExist(err) {
		err = os.Mkdir(w.directory, 0755)
		if err != nil {
			return nil, err
		}
	}
	segmentPath := fmt.Sprintf("%s/%s%.3d%s", w.directory, segmentPrefix, w.currentSegment, logNameSuffix)
	activeSegment, err := os.OpenFile(segmentPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	w.activeSegment = activeSegment
	w.buffer = bufio.NewWriterSize(w.activeSegment, bufferSize)

	go w.startFlushRoutine()
	go w.startFsyncRoutine()

	return w, nil
}

func (w *Wal) ListSegements() (segmentPaths []string, err error) {
	directory := w.directory

	entries, err := os.ReadDir(directory)
	if err != nil {
		return
	}

	var segments []int = make([]int, 0)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, segmentPrefix) && strings.HasSuffix(name, logNameSuffix) {
			replaceString := fmt.Sprintf("%v", segmentPrefix)
			s := strings.ReplaceAll(name, replaceString, "")
			s = strings.ReplaceAll(s, logNameSuffix, "")
			i, err := strconv.Atoi(s)
			if err != nil {
				return []string{}, err
			}
			segments = append(segments, i)
		}
	}

	sort.Slice(segments, func(i, j int) bool {
		return j > i
	})

	for _, segment := range segments {
		segmentPath := fmt.Sprintf("%s/%s%.3d%s", directory, segmentPrefix, segment, logNameSuffix)
		segmentPaths = append(segmentPaths, segmentPath)
	}
	return segmentPaths, nil
}

func (w *Wal) Write(data LogEntry) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.shouldRotate() {
		w.rotate()
	}

	seqNum := w.lsn
	action := data.Action

	keyLength := uint32(len(data.Key))
	valueLength := uint32(len(data.Value))

	key := data.Key
	value := data.Value

	checkSum := computeCrc32(seqNum, action, keyLength, valueLength, key, value)

	var holder strings.Builder
	defer holder.Reset()

	if _, err := holder.Write(uint32ToBytes(checkSum)); err != nil {
		return err
	}
	if _, err := holder.Write(uint64ToBytes(seqNum)); err != nil {
		return err
	}
	if _, err := holder.Write(uint8ToByteSlice(uint8(action))); err != nil {
		return err
	}
	if _, err := holder.Write(uint32ToBytes(keyLength)); err != nil {
		return err
	}
	if _, err := holder.Write(uint32ToBytes(valueLength)); err != nil {
		return err
	}
	if _, err := holder.Write(stringToBytes(key)); err != nil {
		return err
	}
	if _, err := holder.Write(stringToBytes(value)); err != nil {
		return err
	}

	if _, err := w.buffer.Write([]byte(holder.String())); err != nil {
		return err
	}
	w.lsn += 1

	return nil
}

func uint8ToByteSlice(n uint8) []byte {
	return []byte{byte(n)}
}
func uint32ToBytes(n uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, n)
	return b
}
func uint64ToBytes(n uint64) []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, n)
	return b
}
func stringToBytes(d string) []byte {
	return []byte(d)
}

func computeCrc32(seqNum uint64, action ActionType, keyLength uint32, valueLength uint32, key string, value string) uint32 {
	// 1. Create the hasher
	h := crc32.NewIEEE()

	// 2. Create a small scratch buffer to hold numeric types
	// 8 bytes is enough to hold an int64 or two uint32s
	tmp := make([]byte, 8)

	// seqNum (8 bytes)
	binary.LittleEndian.PutUint64(tmp, uint64(seqNum))
	h.Write(tmp)

	// action (4 bytes) - Explicitly cast to uint32
	binary.LittleEndian.PutUint32(tmp[:4], uint32(action))
	h.Write(tmp[:4])

	// keyLength (4 bytes)
	binary.LittleEndian.PutUint32(tmp[:4], keyLength)
	h.Write(tmp[:4])

	// valueLength (4 bytes)
	binary.LittleEndian.PutUint32(tmp[:4], valueLength)
	h.Write(tmp[:4])

	// 3. Write strings directly as byte slices
	h.Write([]byte(key))
	h.Write([]byte(value))

	// 4. Return the final sum
	return h.Sum32()
}

func (w *Wal) shouldRotate() bool {
	fileInfo, err := w.activeSegment.Stat()
	if err != nil {
		fmt.Println("Error while reading stats ", err)
		return false
	}

	if uint64(fileInfo.Size()) >= w.segmentSize {
		fmt.Println("Rotation triggered ", fileInfo.Size())
		return true
	}

	return false
}

func (w *Wal) rotate() (err error) {
	currentSegemnt := w.currentSegment

	nextSegment := currentSegemnt + 1

	//fsync any data
	if err = w.activeSegment.Sync(); err != nil {
		return err
	}
	// close the active segemnt
	if err = w.activeSegment.Close(); err != nil {
		return err
	}

	newSegmentPath := fmt.Sprintf("%s/%s%.3d.log", w.directory, segmentPrefix, nextSegment)
	newActiveSegment, err := os.OpenFile(newSegmentPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)

	if err != nil {
		return err
	}

	w.activeSegment = newActiveSegment
	w.buffer = bufio.NewWriterSize(w.activeSegment, bufferSize)
	w.currentSegment = nextSegment

	return nil

}

func (w *Wal) startFlushRoutine() {
	c := time.Tick(flushInterval * time.Millisecond)
	for next := range c {
		w.mu.Lock()
		if w.buffer == nil {
			continue
		}
		err := w.buffer.Flush()
		if err != nil {
			fmt.Printf("Error flushing WAL buffer: %v\n", err)
		}
		fmt.Printf("%v: Flush WAL buffer \n", next)
		w.mu.Unlock()
	}
}

func (w *Wal) startFsyncRoutine() {

	c := time.Tick(fsyncInterval * time.Millisecond)
	for next := range c {
		w.mu.Lock()
		if w.activeSegment == nil {
			continue
		}
		err := w.activeSegment.Sync()
		if err != nil {
			fmt.Printf("Error syncing WAL active segment: %v\n", err)
		}
		fmt.Printf("%v: Sync WAL active segment \n", next)
		w.mu.Unlock()
	}
}
