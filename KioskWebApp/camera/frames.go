package camera

import "bytes"

var (
	startOfImage = []byte{0xff, 0xd8}
	endOfImage   = []byte{0xff, 0xd9}
)

const maxFrame = 4 << 20

type FrameSplitter struct {
	publish func(frame []byte)
	pending []byte
}

func NewFrameSplitter(publish func(frame []byte)) *FrameSplitter {
	return &FrameSplitter{publish: publish}
}

func (s *FrameSplitter) Write(p []byte) (int, error) {
	s.pending = append(s.pending, p...)
	for {
		start := bytes.Index(s.pending, startOfImage)
		if start < 0 {
			s.pending = s.pending[max(0, len(s.pending)-1):]
			break
		}
		end := bytes.Index(s.pending[start+2:], endOfImage)
		if end < 0 {
			s.pending = s.pending[start:]
			break
		}
		end += start + 4
		s.publish(bytes.Clone(s.pending[start:end]))
		s.pending = s.pending[end:]
	}
	if len(s.pending) > maxFrame {
		s.pending = s.pending[:0]
	}

	return len(p), nil
}
