package converter

import "encoding/binary"

type CustomHeader struct {
	SessionID uint8
	Seq       uint16
}

const headerSize = 3

// Serialize header to []byte
func (h *CustomHeader) ToBytes() []byte {
	b := make([]byte, headerSize)
	b[0] = h.SessionID
	binary.BigEndian.PutUint16(b[1:3], h.Seq)
	return b
}

// Parse header from []byte
func HeaderFromBytes(b []byte) *CustomHeader {
	return &CustomHeader{
		SessionID: b[0],
		Seq:       binary.BigEndian.Uint16(b[1:3]),
	}
}

func AddHeader(data []byte, sID int) []byte {
	h := &CustomHeader{
		SessionID: uint8(sID),
		Seq:       1,
	}

	hdrBytes := h.ToBytes()
	packet := make([]byte, headerSize+len(data))
	copy(packet, hdrBytes)
	copy(packet[headerSize:], data)
	return packet
}
