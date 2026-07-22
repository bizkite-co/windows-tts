package edgetts

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"windows-tts/pkg/logger"
	"windows-tts/pkg/text"
)

const (
	TrustedClientToken   = "6A5AA1D4EAFF4E9FB37E23D68491D6F4"
	BaseURL              = "speech.platform.bing.com/consumer/speech/synthesize/readaloud"
	WssURL               = "wss://" + BaseURL + "/edge/v1?TrustedClientToken=" + TrustedClientToken
	ChromiumFullVersion  = "143.0.3650.75"
	ChromiumMajorVersion = "143"
	SecMSGECVersion      = "1-" + ChromiumFullVersion
	DefaultVoice         = "en-US-AndrewNeural"
	WinEpoch             = 11644473600
)

func generateRandomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func generateSecMSGEC() string {
	ticks := float64(time.Now().UTC().Unix() + WinEpoch)
	ticks -= float64(int64(ticks) % 300)
	ticks *= 1e7

	strToHash := fmt.Sprintf("%.0f%s", ticks, TrustedClientToken)
	hash := sha256.Sum256([]byte(strToHash))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

func dateToString() string {
	return time.Now().UTC().Format("Mon Jan 02 2006 15:04:05 GMT+0000 (Coordinated Universal Time)")
}

func makeSSML(voice, escapedText string) string {
	return fmt.Sprintf(
		"<speak version='1.0' xmlns='http://www.w3.org/2001/10/synthesis' xml:lang='en-US'>"+
			"<voice name='%s'>"+
			"<prosody pitch='+0Hz' rate='+0%%' volume='+0%%'>%s</prosody>"+
			"</voice></speak>",
		voice, escapedText,
	)
}

// StreamSentence streams audio bytes for a single sentence to outChan.
func StreamSentence(ctx context.Context, sentence, voice string, outChan chan<- []byte) error {
	if voice == "" {
		voice = DefaultVoice
	}

	connectID := generateRandomHex(16)
	secMSGEC := generateSecMSGEC()

	fullURL := fmt.Sprintf("%s&ConnectionId=%s&Sec-MS-GEC=%s&Sec-MS-GEC-Version=%s",
		WssURL, connectID, secMSGEC, SecMSGECVersion)

	headers := make(http.Header)
	headers.Set("User-Agent", fmt.Sprintf(
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%s.0.0.0 Safari/537.36 Edg/%s.0.0.0",
		ChromiumMajorVersion, ChromiumMajorVersion,
	))
	headers.Set("Pragma", "no-cache")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("Origin", "chrome-extension://jdiccldimpdaibmpdkjnbmckianbfold")
	headers.Set("Cookie", fmt.Sprintf("muid=%s;", strings.ToUpper(generateRandomHex(16))))

	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second

	conn, _, err := dialer.DialContext(ctx, fullURL, headers)
	if err != nil {
		return fmt.Errorf("websocket dial failed: %w", err)
	}
	defer conn.Close()

	// 1. Send speech.config message
	configMsg := fmt.Sprintf(
		"X-Timestamp:%s\r\n"+
			"Content-Type:application/json; charset=utf-8\r\n"+
			"Path:speech.config\r\n\r\n"+
			`{"context":{"synthesis":{"audio":{"metadataoptions":{"sentenceBoundaryEnabled":"false","wordBoundaryEnabled":"false"},"outputFormat":"audio-24khz-48kbitrate-mono-mp3"}}}}`,
		dateToString(),
	)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(configMsg)); err != nil {
		return fmt.Errorf("write config message failed: %w", err)
	}

	// 2. Send SSML message
	escapedText := text.EscapeXML(text.RemoveIncompatibleCharacters(sentence))
	ssmlPayload := makeSSML(voice, escapedText)
	ssmlMsg := fmt.Sprintf(
		"X-RequestId:%s\r\n"+
			"Content-Type:application/ssml+xml\r\n"+
			"X-Timestamp:%sZ\r\n"+
			"Path:ssml\r\n\r\n%s",
		generateRandomHex(16), dateToString(), ssmlPayload,
	)
	if err := conn.WriteMessage(websocket.TextMessage, []byte(ssmlMsg)); err != nil {
		return fmt.Errorf("write SSML message failed: %w", err)
	}

	// 3. Receive frames
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				return nil
			}
			return fmt.Errorf("websocket read failed: %w", err)
		}

		if msgType == websocket.TextMessage {
			if bytes.Contains(msg, []byte("Path:turn.end")) {
				return nil
			}
		} else if msgType == websocket.BinaryMessage {
			if len(msg) < 2 {
				continue
			}
			headerLen := binary.BigEndian.Uint16(msg[:2])
			if int(2+headerLen) > len(msg) {
				continue
			}
			headers := msg[2 : 2+headerLen]
			if bytes.Contains(headers, []byte("Path:audio")) {
				audioData := msg[2+headerLen:]
				if len(audioData) > 0 {
					select {
					case outChan <- audioData:
					case <-ctx.Done():
						return ctx.Err()
					}
				}
			}
		}
	}
}

// StreamText splits sentences and streams them sequentially or buffered through outChan.
func StreamText(ctx context.Context, sentences []string, voice string, outChan chan<- []byte) error {
	defer close(outChan)

	for _, sentence := range sentences {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		err := StreamSentence(ctx, sentence, voice, outChan)
		if err != nil {
			logger.Log("METRIC: Exception in sentence stream: %v", err)
			return err
		}
	}

	return nil
}
