package main

import (
	"bytes"
	"io"
	"log"
	"math"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

type AudioManager struct {
	context      *audio.Context
	puckHitSound []byte
	wallHitSound []byte
	throwSound   []byte
	restartSound []byte
	spinSound    []byte
	musicTracks  [][]byte
	musicVolume  float64
	musicPlayer  *audio.Player
	currentTrack int
}

func NewAudioManager() *AudioManager {
	return &AudioManager{
		context:     audio.NewContext(44100),
		musicVolume: 0.5,
		musicTracks: [][]byte{soundtrack1, soundtrack2, soundtrack3},
	}
}

func (am *AudioManager) LoadSounds() error {
	am.puckHitSound = am.loadMP3("assets/audio/puck_hit.mp3")
	am.wallHitSound = am.loadMP3("assets/audio/wall_hit.mp3")
	am.throwSound = am.loadMP3("assets/audio/throw.mp3")
	am.restartSound = am.loadMP3("assets/audio/restart.mp3")
	am.spinSound = am.loadMP3("assets/audio/spin.mp3")
	return nil
}

func (am *AudioManager) loadMP3(path string) []byte {
	f, err := embeddedAssets.Open(path)
	if err != nil {
		log.Printf("Error opening %s: %v", path, err)
		return []byte{}
	}
	defer f.Close()
	decoded, err := mp3.DecodeWithSampleRate(am.context.SampleRate(), f)
	if err != nil {
		log.Printf("Warning: could not decode %s: %v", path, err)
		return []byte{}
	}
	data, _ := io.ReadAll(decoded)
	return data
}

func (am *AudioManager) PlaySound(soundData []byte, impactSpeed, x float64) {
	if len(soundData) == 0 {
		return
	}
	// Calculate volume (0-1) based on impact speed
	vol := math.Sqrt(impactSpeed / MaxForce)
	if vol > 1.0 {
		vol = 1.0
	}
	// Calculate stereo pan (-1 to 1)
	pan := (x / ScreenWidth * 2.0) - 1.0
	pan = clamp(pan, -1.0, 1.0)
	soundReader := bytes.NewReader(soundData)
	currentPan := pan
	panStream := NewStereoPanStream(soundReader, &currentPan)
	player, err := am.context.NewPlayer(panStream)
	if err != nil {
		log.Printf("Warning: could not create sound effect player: %v", err)
		return
	}
	player.SetVolume(vol)
	player.Play()
}

func (am *AudioManager) PlayTrack(index int) {
	if am.musicPlayer != nil && am.musicPlayer.IsPlaying() {
		am.musicPlayer.Close()
	}
	trackData := am.musicTracks[index]
	stream, err := vorbis.DecodeWithSampleRate(am.context.SampleRate(), bytes.NewReader(trackData))
	if err != nil {
		log.Printf("Warning: could not decode music stream: %v", err)
		return
	}
	loop := audio.NewInfiniteLoop(stream, stream.Length())
	am.musicPlayer, _ = am.context.NewPlayer(loop)
	am.musicPlayer.SetVolume(am.musicVolume)
	am.musicPlayer.Play()
	am.currentTrack = index
}

func (am *AudioManager) AdjustVolume(delta float64) {
	am.musicVolume = clamp(am.musicVolume+delta, 0.0, 1.0)
	if am.musicPlayer != nil {
		am.musicPlayer.SetVolume(am.musicVolume)
	}
}

func (am *AudioManager) NextTrack() {
	am.currentTrack = (am.currentTrack + 1) % len(am.musicTracks)
	am.PlayTrack(am.currentTrack)
}

func (am *AudioManager) PreviousTrack() {
	am.currentTrack--
	if am.currentTrack < 0 {
		am.currentTrack = len(am.musicTracks) - 1
	}
	am.PlayTrack(am.currentTrack)
}

// StereoPanStream applies stereo panning to audio
type StereoPanStream struct {
	source io.ReadSeeker
	pan    *float64
}

func NewStereoPanStream(source io.ReadSeeker, pan *float64) *StereoPanStream {
	return &StereoPanStream{source: source, pan: pan}
}

func (s *StereoPanStream) Read(p []byte) (n int, err error) {
	n, err = s.source.Read(p)
	// Apply stereo panning (16-bit stereo: 4 bytes per sample)
	for i := 0; i < n-3; i += 4 {
		left := int16(p[i]) | int16(p[i+1])<<8
		right := int16(p[i+2]) | int16(p[i+3])<<8
		// Constant power panning
		angle := (*(s.pan) + 1.0) * math.Pi / 4.0
		leftGain := math.Cos(angle)
		rightGain := math.Sin(angle)
		newLeft := int16(float64(left) * leftGain)
		newRight := int16(float64(right) * rightGain)
		p[i] = byte(newLeft)
		p[i+1] = byte(newLeft >> 8)
		p[i+2] = byte(newRight)
		p[i+3] = byte(newRight >> 8)
	}
	return n, err
}

func (s *StereoPanStream) Seek(offset int64, whence int) (int64, error) {
	return s.source.Seek(offset, whence)
}
