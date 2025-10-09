package converter

import (
	"net"
	"os"

	crypto2 "udp2raw/internal/crypto"
	icmp2 "udp2raw/internal/icmp"
	"udp2raw/internal/udp"

	"github.com/rs/zerolog/log"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

type Converter struct {
	sm  SessionManager
	key crypto2.Key
}

func NewConverter(password string) *Converter {
	return &Converter{
		sm:  *NewSessionManager(),
		key: crypto2.NewKey(password, ""),
	}
}

func (c *Converter) UDP2ICMP(udpPacket udp.UDPPacket) icmp2.ICMPPacket {
	data, ip, port := c.FromUDP(udpPacket)
	encData, _ := c.key.Encrypt(data)
	sID := c.sm.GetOrCreate(ip, port).ID
	icmpPacket := c.ToICMP(encData, sID)
	log.Debug().Str("src_addr", ip).Int("src_port", port).Int("session_id", sID).Int("bytes", len(data)).Msg("Converted UDP to ICMP")
	return icmpPacket
}

func (c *Converter) ICMP2UDP(icmpPacket icmp2.ICMPPacket) (udp.UDPPacket, error) {
	encData, sID := c.FromICMP(icmpPacket)
	session, err := c.sm.Get(sID)
	if err != nil {
		log.Error().Err(err).Int("session_id", sID).Msg("Failed to get session for ICMP packet")
		return udp.UDPPacket{}, err
	}
	data, _ := c.key.Decrypt(encData)
	udpPacket := c.ToUDP(data, session.IP, session.Port)
	log.Debug().Int("session_id", sID).Str("dst_addr", session.IP).Int("dst_port", session.Port).Int("bytes", len(data)).Msg("Converted ICMP to UDP")
	return udpPacket, nil
}

func (c *Converter) FromUDP(udpPacket udp.UDPPacket) ([]byte, string, int) {
	ip := udpPacket.Addr.IP
	port := udpPacket.Addr.Port
	data := udpPacket.Data
	return data, ip.String(), port
}

func (c *Converter) ToUDP(data []byte, ip string, port int) udp.UDPPacket {
	addr := net.UDPAddr{IP: net.ParseIP(ip), Port: port}
	return udp.UDPPacket{Data: data, Addr: &addr}
}

func (c *Converter) ToICMP(data []byte, sID int) icmp2.ICMPPacket {
	data = AddHeader(data, sID)
	icmpMessage := ICMPWrapper(data)
	data, err := icmpMessage.Marshal(nil)
	if err != nil {
		log.Error().Err(err).Int("session_id", sID).Msg("Failed to marshal ICMP message")
	}
	return icmp2.ICMPPacket{Data: data}
}

func (c *Converter) FromICMP(icmpPacket icmp2.ICMPPacket) ([]byte, int) {
	icmpData := ExtractICMPPayload(icmpPacket.Data)
	if len(icmpData) < headerSize {
		log.Error().Int("bytes", len(icmpData)).Msg("ICMP payload too short for header")
		return nil, 0
	}
	header := HeaderFromBytes(icmpData)
	data := icmpData[headerSize:]
	return data, int(header.SessionID)
}

func ICMPWrapper(data []byte) icmp.Message {
	return icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			ID:   os.Getpid() & 0xffff,
			Seq:  0,
			Data: data,
		},
	}
}

func ExtractICMPPayload(data []byte) []byte {
	msg, err := icmp.ParseMessage(ipv4.ICMPTypeEchoReply.Protocol(), data)
	if err != nil {
		log.Error().Err(err).Msg("Failed to parse ICMP message")
		return nil
	}

	body, ok := msg.Body.(*icmp.Echo)
	if !ok {
		log.Error().Msg("Unexpected ICMP body type")
		return nil
	}
	return body.Data
}
