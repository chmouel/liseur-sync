//go:build unix

package content

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
)

var errInvalidTrack = errors.New("invalid or unsupported audiobook track")

// Read the stream once through a hashing reader. Count samples rather than
// estimating duration from bitrate, which drifts on variable-rate speech.
func mp3Duration(ctx context.Context, r *bufio.Reader) (float64, error) {
	var seconds float64
	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		h, err := r.Peek(4)
		if err != nil {
			if errors.Is(err, io.EOF) && seconds > 0 {
				return seconds, nil
			}
			return 0, errInvalidTrack
		}
		if seconds == 0 && h[0] == 0 {
			if _, err := r.Discard(1); err != nil {
				return 0, err
			}
			continue
		}
		if string(h[:3]) == "ID3" {
			tag, err := r.Peek(10)
			if err != nil {
				return 0, errInvalidTrack
			}
			size := 0
			for _, v := range tag[6:] {
				if v > 127 {
					return 0, errInvalidTrack
				}
				size = size*128 + int(v)
			}
			if tag[3] == 4 && tag[5]&0x10 != 0 {
				size += 10
			} // ID3v2.4 footer
			if _, err = r.Discard(10 + size); err != nil {
				return 0, err
			}
			continue
		}
		if seconds > 0 && (string(h[:3]) == "TAG" || string(h) == "APET" || h[0] == 0) {
			_, err = io.Copy(io.Discard, r)
			return seconds, err
		}
		version, rateIndex := h[1]>>3&3, h[2]>>2&3
		if h[0] != 255 || h[1]&0xe6 != 0xe2 || version == 1 || rateIndex == 3 {
			return 0, errInvalidTrack
		}
		rate := [...]int{44100, 48000, 32000}[rateIndex]
		kbps := [16]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[h[2]>>4]
		samples := 1152
		if version != 3 { // MPEG-2 and MPEG-2.5 Layer III
			kbps = [16]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[h[2]>>4]
			samples = 576
			rate /= 2
			if version == 0 {
				rate /= 2
			}
		}
		if kbps == 0 {
			return 0, errInvalidTrack
		}
		size := samples*125*kbps/rate + int(h[2]>>1&1)
		frame, err := r.Peek(size)
		if err != nil {
			return 0, errInvalidTrack
		}
		// The Xing/Info seek table occupies a frame but is excluded from
		// the demuxer's sample count.
		offset := 36
		if version != 3 {
			offset = 21
		}
		if h[3]>>6 == 3 {
			offset = 21
			if version != 3 {
				offset = 13
			}
		}
		if seconds > 0 || len(frame) < offset+4 || (string(frame[offset:offset+4]) != "Xing" && string(frame[offset:offset+4]) != "Info") {
			seconds += float64(samples) / float64(rate)
		}
		if _, err = r.Discard(size); err != nil {
			return 0, err
		}
	}
}

// Ogg Vorbis and Opus both end with an absolute sample position. Reject
// multiplexed streams and chained logical bitstreams.
func oggDuration(ctx context.Context, r *bufio.Reader) (float64, error) {
	var rate, serial uint32
	var samples int64
	var header [27]byte
	var sizes [255]byte
	for {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if _, err := io.ReadFull(r, header[:]); err != nil {
			return 0, err
		}
		if string(header[:5]) != "OggS\x00" {
			return 0, errInvalidTrack
		}
		segments := sizes[:header[26]]
		if _, err := io.ReadFull(r, segments); err != nil {
			return 0, err
		}
		size := 0
		for _, n := range segments {
			size += int(n)
		}
		if rate == 0 {
			if header[5]&2 == 0 || size < 16 {
				return 0, errInvalidTrack
			}
			id, err := r.Peek(16)
			if err != nil {
				return 0, err
			}
			switch {
			case bytes.HasPrefix(id, []byte("OpusHead")) && size >= 19:
				// Transcribe uses ffprobe format.duration, which includes
				// pre-skip in the final granule position.
				rate = 48000
			case bytes.HasPrefix(id, []byte("\x01vorbis")):
				rate = binary.LittleEndian.Uint32(id[12:])
			default:
				return 0, errInvalidTrack
			}
			serial = binary.LittleEndian.Uint32(header[14:])
		}
		if rate == 0 || serial != binary.LittleEndian.Uint32(header[14:]) {
			return 0, errInvalidTrack
		}
		if _, err := r.Discard(size); err != nil {
			return 0, err
		}
		// Pages without a completed packet can carry a -1 granule.
		if granule := int64(binary.LittleEndian.Uint64(header[6:])); granule >= 0 {
			samples = granule
		}
		if header[5]&4 != 0 {
			if _, err := r.Peek(1); err != io.EOF || samples <= 0 {
				return 0, errInvalidTrack
			}
			return float64(samples) / float64(rate), nil
		}
	}
}
