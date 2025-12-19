package core

// import (
// 	"encoding/binary"
// 	"fmt"
// 	"io"
// 	"os"
// 	"strings"
// )

// type Wal struct {
// 	file *os.File
// }

// var _ fmt.Stringer = (*Wal)(nil)

// func NewWal() (*Wal, error) {
// 	file, err := os.OpenFile("./test-log", os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
// 	if err != nil {
// 		return nil, err
// 	}
// 	w := Wal{
// 		file: file,
// 	}
// 	return &w, nil
// }

// func (w *Wal) Write(data []byte) (err error) {
// 	length := uint32(len(data))

// 	header := make([]byte, 4)

// 	binary.BigEndian.PutUint32(header, length)

// 	_, err = w.file.Write(header)
// 	if err != nil {
// 		return err
// 	}

// 	_, err = w.file.Write(data)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }

// func (w *Wal) Read() (data string, err error) {
// 	var result strings.Builder
// 	header := make([]byte, 4)

// 	var offset int64 = 0
// 	for {
// 		n, err := w.file.ReadAt(header, offset)
// 		offset += 4
// 		if err == io.EOF && n == 0 {
// 			break
// 		}
// 		if err != nil {
// 			return "", err
// 		}
// 		if n < 4 {
// 			break
// 		}
// 		length := binary.BigEndian.Uint32(header)

// 		result.WriteString(fmt.Sprintf("length=%d ", length))

// 		data := make([]byte, length)
// 		n, err = w.file.ReadAt(data, offset)
// 		if err != nil {
// 			return "", err
// 		}
// 		if uint32(n) < length {
// 			break
// 		}

// 		offset += int64(length)
// 		result.Write(data)
// 		result.WriteByte('\n')

// 	}

// 	return result.String(), nil
// }

// func (w *Wal) String() string {
// 	if w == nil {
// 		return "Wal<nil>"
// 	}

// 	if w.file == nil {
// 		return "Wal{file: <nil>}"
// 	}

// 	return fmt.Sprintf(
// 		"Wal{path=%q, fd=%d}",
// 		w.file.Name(),
// 		w.file.Fd(),
// 	)
// }
