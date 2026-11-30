package artwork

import (
	"errors"
	"io"
)

var ErrLimit = errors.New("cover stream exceeds size limit")
var ErrEmpty = errors.New("cover stream is empty")

func ReadBytes(r io.Reader, limit int64) ([]byte, error) {
	if limit < 1 || limit > 8<<20 {
		return nil, ErrLimit
	}
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, ErrLimit
	}
	if len(b) == 0 {
		return nil, ErrEmpty
	}
	return b, nil
}
