package udp

import (
	"fmt"
	"net"

	"github.com/rs/zerolog/log"
)

type UDPPacket struct {
	Data []byte
	Addr *net.UDPAddr
}

type Listener struct {
	IP         net.IP
	Port       int
	BufferSize int
	Conn       *net.UDPConn
	Read       chan<- UDPPacket // receives from network -> app
	Write      <-chan UDPPacket // receives from app -> network
}

func NewListener(ip string, port int, bufferSize int, readCh chan<- UDPPacket, writeCh <-chan UDPPacket) *Listener {
	netIP := net.ParseIP(ip)
	return &Listener{
		IP:         netIP,
		Port:       port,
		BufferSize: bufferSize,
		Conn:       nil,
		Read:       readCh,
		Write:      writeCh,
	}
}

func (l *Listener) MakeConn() error {
	addr := &net.UDPAddr{IP: l.IP, Port: l.Port}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return fmt.Errorf("failed to start listener: %w", err)
	}
	l.Conn = conn
	log.Info().Str("addr", addr.String()).Msg("UDP listener created")
	return nil
}

func (l *Listener) Listen() {
	buff := make([]byte, l.BufferSize)

	for {
		n, addr, err := l.Conn.ReadFromUDP(buff)
		if err != nil {
			log.Error().Err(err).Str("addr", addr.String()).Msg("Failed to read UDP packet")
			continue
		}

		data := make([]byte, n)
		copy(data, buff[:n])
		packet := UDPPacket{Data: data, Addr: addr}
		select {
		case l.Read <- packet:
			log.Info().Str("addr", addr.String()).Int("bytes", n).Msg("Received UDP packet")
		default:
			log.Warn().Str("addr", addr.String()).Int("bytes", n).Msg("Dropped UDP packet: read channel full")
		}
	}
}

func (l *Listener) Send() {
	for packet := range l.Write {
		n, err := l.Conn.WriteToUDP(packet.Data, packet.Addr)
		if err != nil {
			log.Error().Err(err).Str("addr", packet.Addr.String()).Int("bytes", len(packet.Data)).Msg("Failed to send UDP packet")
			continue
		}
		log.Info().Str("addr", packet.Addr.String()).Int("bytes", n).Msg("Sent UDP packet")
	}
}
