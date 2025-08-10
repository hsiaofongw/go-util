package util

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
)

type Packet struct {
	align      int
	padding    int // Smallest number x such that MessageLength + x is the smallest multiple of 2^Align
	netPadding int // Padding = NetPadding + sizeof(header fields)
	msgLen     int // Message length
	frame      []byte
}

func (pkt *Packet) Preview() string {
	sb := new(strings.Builder)

	fmt.Fprintf(sb, "  Align: %d\n", pkt.align)
	fmt.Fprintf(sb, "  Padding: %d\n", pkt.padding)
	fmt.Fprintf(sb, "  NetPadding: %d\n", pkt.netPadding)
	fmt.Fprintf(sb, "  MsgLen: %d\n", pkt.msgLen)
	fmt.Fprintf(sb, "  Frame: <binary %d bytes>\n", len(pkt.frame))

	return fmt.Sprintf("Packet {\n%s\n}", sb.String())
}

func previewFrame(frame []byte, octetsPerRow int) string {
	sb := new(strings.Builder)

	for i := 0; i < len(frame); i++ {
		fmt.Fprintf(sb, "%02x", frame[i])

		colIdx := i % octetsPerRow
		if colIdx != octetsPerRow-1 {
			fmt.Fprint(sb, " ")
		} else {
			fmt.Fprint(sb, "\n")
		}
	}

	return sb.String()
}

func (pkt *Packet) FramePreview(octetsPerRow int) string {
	return previewFrame(pkt.frame, octetsPerRow)
}

func (pkt *Packet) MessagePreview(octetsPerRow int) string {
	return previewFrame(pkt.Message(), octetsPerRow)
}

func (pkt *Packet) FullPreview(octetsPerRow int) string {
	return fmt.Sprintf("%s\n\nFrame:\n%s\nMessage:\n%s", pkt.Preview(), pkt.FramePreview(octetsPerRow), pkt.MessagePreview(octetsPerRow))
}

// int32 msgLen (4 bytes) +
// int32 netPadding (4 bytes) +
// int32 align  (4 bytes)
const sizeOfHdrFields int32 = 4 + 4 + 4

func NewPacketFromMessage(msg []byte, align int) *Packet {
	pkt := new(Packet)
	pkt.msgLen = len(msg)
	pkt.align = align

	hdrBuf := new(bytes.Buffer)
	var msgLen int32 = int32(pkt.msgLen)
	binary.Write(hdrBuf, binary.LittleEndian, msgLen)

	var roundUpMsgLen int32 = RoundUpToNthPowerOf2(msgLen+sizeOfHdrFields, int32(align))
	pkt.netPadding = int(roundUpMsgLen) - pkt.msgLen - int(sizeOfHdrFields)
	pkt.padding = pkt.netPadding + int(sizeOfHdrFields)

	binary.Write(hdrBuf, binary.LittleEndian, int32(pkt.netPadding))
	binary.Write(hdrBuf, binary.LittleEndian, int32(align))

	hdrBytes := hdrBuf.Bytes()
	pkt.frame = make([]byte, len(hdrBytes)+pkt.netPadding+pkt.msgLen)
	copy(pkt.frame[:len(hdrBytes)], hdrBytes)
	for i := 0; i < pkt.netPadding; i++ {
		pkt.frame[i+len(hdrBytes)] = 0
	}
	copy(pkt.frame[(len(hdrBytes)+pkt.netPadding):], msg)

	return pkt
}

var ErrInsufficientFrameLength error = fmt.Errorf("insufficient frame length")
var ErrBrokenPacket error = fmt.Errorf("broken packet")

func NewPacketFromFrame(frame []byte) (*Packet, error) {
	pkt := new(Packet)
	pkt.frame = make([]byte, len(frame))
	copy(pkt.frame, frame)
	rdr := bytes.NewReader(frame)

	var msgLen int32
	if rdr.Len() < 4 {
		return nil, ErrInsufficientFrameLength
	}

	if err := binary.Read(rdr, binary.LittleEndian, &msgLen); err != nil {
		return nil, err
	}

	if msgLen < 0 {
		return nil, ErrBrokenPacket
	}

	pkt.msgLen = int(msgLen)

	var netPadding int32
	if rdr.Len() < 4 {
		return nil, ErrInsufficientFrameLength
	}

	if err := binary.Read(rdr, binary.LittleEndian, &netPadding); err != nil {
		return nil, err
	}

	if netPadding < 0 {
		return nil, ErrBrokenPacket
	}

	pkt.netPadding = int(netPadding)
	pkt.padding = pkt.netPadding + int(sizeOfHdrFields)

	var align int32
	if rdr.Len() < 4 {
		return nil, ErrInsufficientFrameLength
	}

	if err := binary.Read(rdr, binary.LittleEndian, &align); err != nil {
		return nil, err
	}

	if align < 0 {
		return nil, ErrBrokenPacket
	}

	pkt.align = int(align)

	roundUpMsgLen := RoundUpToNthPowerOf2(msgLen+sizeOfHdrFields, align)
	if roundUpMsgLen != msgLen+sizeOfHdrFields+netPadding {
		return nil, ErrBrokenPacket
	}

	return pkt, nil
}

func (pkt *Packet) Frame() []byte {
	return pkt.frame
}

func (pkt *Packet) Message() []byte {
	return pkt.frame[pkt.padding:]
}

func (pkt *Packet) Align() int {
	return pkt.align
}

func EncodePacket(pkt *Packet, secret []byte) (*Packet, error) {
	blk, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}

	plaintext := pkt.Frame()
	ciphertext := make([]byte, aes.BlockSize+len(plaintext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}

	mode := cipher.NewCBCEncrypter(blk, iv)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], []byte(plaintext))

	return NewPacketFromMessage(ciphertext, pkt.Align()), nil
}

var ErrCipherTextTooShort error = fmt.Errorf("ciphertext too short")
var ErrCipherTextSizeInvalid error = fmt.Errorf("ciphertext is not a multiple of the block size")

func DecodePacket(pkt *Packet, secret []byte) (*Packet, error) {
	blk, err := aes.NewCipher(secret)
	if err != nil {
		panic(err)
	}

	ciphertext := pkt.Message()

	if len(ciphertext) < aes.BlockSize {
		return nil, ErrCipherTextTooShort
	}
	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]

	// CBC mode always works in whole blocks.
	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, ErrCipherTextSizeInvalid
	}

	mode := cipher.NewCBCDecrypter(blk, iv)
	mode.CryptBlocks(ciphertext, ciphertext)

	return NewPacketFromFrame(ciphertext)
}

func TestPacket() {
	msg := "hello, world! abc 123456789"
	msgBytes := []byte(msg)
	defaultAlign := 4
	octetsPerRow := 16
	for i := 0; i < len(msgBytes); i++ {
		slc := msgBytes[:i+1]
		pkt := NewPacketFromMessage(slc, defaultAlign)
		fmt.Printf("[%d] pkt0:\n%s\n\nFrame:\n%s\nMessage:\n%s\n\n", i, pkt.Preview(), pkt.FramePreview(octetsPerRow), pkt.MessagePreview(octetsPerRow))

		pkt1, err := NewPacketFromFrame(pkt.Frame())
		if err != nil {
			panic(err)
		}

		fmt.Printf("[%d] pkt1:\n%s\n\nFrame:\n%s\nMessage:\n%s\n\n", i, pkt1.Preview(), pkt1.FramePreview(octetsPerRow), pkt.MessagePreview(octetsPerRow))
	}
}

func TestPacketCipher() {
	msg := "hello, world! abc 123456789"
	msgBytes := []byte(msg)
	defaultAlign := 4
	octetsPerRow := 16

	sec := make([]byte, 32)
	_, err := rand.Read(sec)
	if err != nil {
		panic(err)
	}

	for i := 0; i < len(msgBytes); i++ {
		slc := msgBytes[:i+1]
		pkt := NewPacketFromMessage(slc, defaultAlign)

		fmt.Printf("[%d] Original:\n%s\n\n", i, pkt.FullPreview(octetsPerRow))

		encPkt, err := EncodePacket(pkt, sec)
		if err != nil {
			panic(err)
		}

		fmt.Printf("[%d] Encrypted:\n%s\n\n", i, encPkt.FullPreview(octetsPerRow))

		decPkt, err := DecodePacket(encPkt, sec)
		if err != nil {
			panic(err)
		}

		fmt.Printf("[%d] Decrypted:\n%s\n\n", i, decPkt.FullPreview(octetsPerRow))

		eq1 := bytes.Equal(decPkt.Frame(), pkt.Frame())
		eq2 := bytes.Equal(decPkt.Message(), pkt.Message())
		if eq1 && eq2 {
			fmt.Printf("[%d] Test: Pass\n\n\n", i)
		} else {
			fmt.Printf("[%d] Test: Failed\n\n\n", i)
			panic("test failed")
		}
	}
}
