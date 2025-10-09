package main

import (
	"udp2raw/internal/config"
	"udp2raw/internal/converter"
	icmp2 "udp2raw/internal/icmp"
	"udp2raw/internal/udp"

	"github.com/rs/zerolog/log"
)

func main() {
	// Load configuration
	cfg, err := config.LoadFromFile("config.toml")
	if err != nil {
		log.Fatal().Err(err).Str("file", "config.toml").Msg("Failed to load configuration")
	}

	log.Info().
		Str("mode", cfg.Mode).
		Str("udp_addr", cfg.UDPListenAddr).
		Str("icmp_ip", cfg.ICMPListenIP).
		Str("remote_ip", cfg.RemoteIP).
		Int("packet_size", cfg.PacketSize).
		Int("buffer_size", cfg.BufferSize).
		Msg("Configuration loaded")

	cv := converter.NewConverter(cfg.Password)
	log.Debug().Msg("Converter initialized")

	udpRead := make(chan udp.UDPPacket, cfg.BufferSize)
	udpWrite := make(chan udp.UDPPacket, cfg.BufferSize)
	udpListener := udp.NewListener(cfg.UDPListenIP, cfg.UDPListenPort, cfg.PacketSize, udpRead, udpWrite)
	if err := udpListener.MakeConn(); err != nil {
		log.Fatal().Err(err).Str("addr", cfg.UDPListenAddr).Msg("Failed to create UDP listener")
	}
	go udpListener.Listen()
	go udpListener.Send()

	icmpRead := make(chan icmp2.ICMPPacket, cfg.BufferSize)
	icmpWrite := make(chan icmp2.ICMPPacket, cfg.BufferSize)
	icmpListener := icmp2.NewListener(cfg.ICMPListenIP, cfg.RemoteIP, cfg.PacketSize, icmpRead, icmpWrite)
	if err := icmpListener.MakeConn(); err != nil {
		log.Fatal().Err(err).Str("ip", cfg.ICMPListenIP).Msg("Failed to create ICMP listener")
	}
	go icmpListener.Listen()
	go icmpListener.Send()

	go func() {
		for icmpPacket := range icmpRead {
			udpPacket, err := cv.ICMP2UDP(icmpPacket)
			if err != nil {
				log.Error().Err(err).Msg("Failed to convert ICMP to UDP")
				continue
			}
			select {
			case udpWrite <- udpPacket:
				log.Debug().Str("addr", udpPacket.Addr.String()).Int("bytes", len(udpPacket.Data)).Msg("Forwarded ICMP to UDP")
			default:
				log.Warn().Str("addr", udpPacket.Addr.String()).Int("bytes", len(udpPacket.Data)).Msg("Dropped UDP packet: write channel full")
			}
		}
	}()

	for udpPacket := range udpRead {
		icmpPacket := cv.UDP2ICMP(udpPacket)
		select {
		case icmpWrite <- icmpPacket:
			log.Debug().Str("src_addr", udpPacket.Addr.String()).Str("dst_ip", cfg.RemoteIP).Int("bytes", len(udpPacket.Data)).Msg("Forwarded UDP to ICMP")
		default:
			log.Warn().Str("src_addr", udpPacket.Addr.String()).Str("dst_ip", cfg.RemoteIP).Int("bytes", len(udpPacket.Data)).Msg("Dropped ICMP packet: write channel full")
		}
	}
}
