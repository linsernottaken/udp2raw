package icmp

import (
	"fmt"
	"net"

	"github.com/rs/zerolog/log"
	"golang.org/x/net/icmp"
)

type ICMPPacket struct {
	Data []byte
}

type Listener struct {
	DstIP      net.IP
	IP         net.IP
	BufferSize int
	Conn       *icmp.PacketConn
	Read       chan<- ICMPPacket // receives from network -> app
	Write      <-chan ICMPPacket // receives from app -> network
}

func NewListener(ip string, dstIP string, bufferSize int, readCh chan<- ICMPPacket, writeCh <-chan ICMPPacket) *Listener {
	return &Listener{
		IP:         net.ParseIP(ip),
		DstIP:      net.ParseIP(dstIP),
		BufferSize: bufferSize,
		Conn:       nil,
		Read:       readCh,
		Write:      writeCh,
	}
}

func (l *Listener) MakeConn() error {
	conn, err := icmp.ListenPacket("ip4:icmp", l.IP.String())
	if err != nil {
		return fmt.Errorf("failed to start ICMP listener: %w", err)
	}
	l.Conn = conn
	log.Info().Str("ip", l.IP.String()).Str("dst_ip", l.DstIP.String()).Msg("ICMP listener created")
	return nil
}

func (l *Listener) Listen() {
	buff := make([]byte, l.BufferSize)
	for {
		n, addr, err := l.Conn.ReadFrom(buff)
		if err != nil {
			log.Error().Err(err).Str("addr", addr.String()).Msg("Failed to read ICMP packet")
			continue
		}

		ipAddr, ok := addr.(*net.IPAddr)
		if !ok || !l.DstIP.Equal(ipAddr.IP) {
			log.Warn().Str("addr", addr.String()).Str("expected_ip", l.DstIP.String()).Msg("Dropped ICMP packet from invalid source")
			continue
		}

		data := make([]byte, n)
		copy(data, buff[:n])
		packet := ICMPPacket{Data: data}

		select {
		case l.Read <- packet:
			log.Info().Str("addr", addr.String()).Int("bytes", n).Msg("Received ICMP packet")
		default:
			log.Warn().Str("addr", addr.String()).Int("bytes", n).Msg("Dropped ICMP packet: read channel full")
		}
	}
}

func (l *Listener) Send() {
	for packet := range l.Write {
		n, err := l.Conn.WriteTo(packet.Data, &net.IPAddr{IP: l.DstIP})
		if err != nil {
			log.Error().Err(err).Str("dst_ip", l.DstIP.String()).Int("bytes", len(packet.Data)).Msg("Failed to send ICMP packet")
			continue
		}
		log.Info().Str("dst_ip", l.DstIP.String()).Int("bytes", n).Msg("Sent ICMP packet")
	}
}
