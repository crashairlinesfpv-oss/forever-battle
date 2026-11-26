package tail

import (
	"bytes"
	"io"
	"os"
	"strings"
)

// Reader returns complete new lines from a growing file.
// Offset stays at the start of a partial trailing line so a restart can finish it.
type Reader struct {
	Path   string
	Offset int64
}

func (r *Reader) Next() ([]string, error) {
	file, err := os.Open(r.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.Size() < r.Offset {
		r.Offset = 0
	}
	start := r.Offset
	if _, err := file.Seek(start, 0); err != nil {
		return nil, err
	}
	chunk := make([]byte, info.Size()-start)
	n, err := file.Read(chunk)
	if n == 0 {
		if err != nil && err != io.EOF {
			return nil, err
		}
		return nil, nil
	}
	data := chunk[:n]
	var lines []string
	for {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		line := strings.TrimRight(string(data[:i]), "\r")
		data = data[i+1:]
		if line != "" {
			lines = append(lines, line)
		}
	}
	r.Offset = start + int64(n-len(data))
	return lines, nil
}
