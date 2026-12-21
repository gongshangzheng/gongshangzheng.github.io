package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	riffMagic = []byte("RIFF")
	webpMagic = []byte("WEBP")
)

const webpHeaderReadLimit = 64 * 1024

func ReadWebPDimensions(path string) (int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, fmt.Errorf("open webp %s: %w", path, err)
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, webpHeaderReadLimit))
	if err != nil {
		return 0, 0, fmt.Errorf("read webp %s: %w", path, err)
	}
	w, h, err := ParseWebPDimensions(data)
	if err != nil {
		return 0, 0, fmt.Errorf("parse webp dimensions %s: %w", path, err)
	}
	return w, h, nil
}

func ParseWebPDimensions(data []byte) (int, int, error) {
	if len(data) < 12 || !bytes.Equal(data[0:4], riffMagic) || !bytes.Equal(data[8:12], webpMagic) {
		return 0, 0, errors.New("invalid RIFF/WEBP header")
	}

	offset := 12
	for offset+8 <= len(data) {
		chunkType := string(data[offset : offset+4])
		chunkSize := int(binary.LittleEndian.Uint32(data[offset+4 : offset+8]))
		payloadStart := offset + 8
		payloadEnd := payloadStart + chunkSize
		if payloadEnd > len(data) {
			return 0, 0, fmt.Errorf("truncated %q chunk", chunkType)
		}
		payload := data[payloadStart:payloadEnd]

		switch chunkType {
		case "VP8X":
			if len(payload) < 10 {
				return 0, 0, errors.New("truncated VP8X chunk")
			}
			w := 1 + int(payload[4]) + int(payload[5])<<8 + int(payload[6])<<16
			h := 1 + int(payload[7]) + int(payload[8])<<8 + int(payload[9])<<16
			return w, h, nil
		case "VP8L":
			if len(payload) < 5 || payload[0] != 0x2f {
				return 0, 0, errors.New("invalid VP8L chunk")
			}
			bits := binary.LittleEndian.Uint32(payload[1:5])
			w := int(bits&0x3fff) + 1
			h := int((bits>>14)&0x3fff) + 1
			return w, h, nil
		case "VP8 ":
			if len(payload) < 10 || payload[3] != 0x9d || payload[4] != 0x01 || payload[5] != 0x2a {
				return 0, 0, errors.New("invalid VP8 chunk")
			}
			w := int(binary.LittleEndian.Uint16(payload[6:8]) & 0x3fff)
			h := int(binary.LittleEndian.Uint16(payload[8:10]) & 0x3fff)
			return w, h, nil
		}

		// RIFF chunks are padded to an even byte boundary.
		offset = payloadEnd + (chunkSize & 1)
	}

	return 0, 0, errors.New("no VP8/VP8L/VP8X dimension chunk found")
}
