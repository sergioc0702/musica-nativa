package audio

import (
	"fmt"
	"unsafe"

	"github.com/gen2brain/malgo"
)

// closeDevice stops the current output. The caller holds deviceMu.
func (p *AudioPlayer) closeDevice() {
	if p.device != nil {
		p.device.Uninit()
		p.device = nil
	}
	p.outputRunning = false
}

// SetOutput opens deviceID ("" for the Windows default) in the given mode and
// returns the mode and device actually in use. Exclusive mode falls back to
// shared mode on the same device. If the device cannot be opened at all, the
// previous output is restored and the error is returned.
func (p *AudioPlayer) SetOutput(mode, deviceID string) (string, string, error) {
	if mode != "exclusive" {
		mode = "shared"
	}
	p.deviceMu.Lock()
	defer p.deviceMu.Unlock()
	p.mu.Lock()
	previousMode, previousID, wasReady := p.mode, p.deviceID, p.ready
	p.mu.Unlock()

	p.closeDevice()
	actualMode, err := p.openOutput(mode, deviceID)
	actualID := deviceID
	restored := false
	if err != nil && wasReady && deviceID != previousID {
		if restoredMode, restoreErr := p.openOutput(previousMode, previousID); restoreErr == nil {
			actualMode, actualID, restored = restoredMode, previousID, true
		}
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	p.mode, p.deviceID, p.ready = actualMode, actualID, p.device != nil
	switch {
	case restored:
		p.lastErr = "No se pudo cambiar el dispositivo de audio: " + err.Error()
	case err != nil:
		p.lastErr = "No se pudo iniciar el dispositivo de audio: " + err.Error()
	case mode == "exclusive" && actualMode == "shared":
		p.lastErr = "El dispositivo no admite modo exclusivo; se mantuvo la salida compartida."
	default:
		p.lastErr = ""
	}
	return p.mode, p.deviceID, err
}

// openOutput starts deviceID in mode, falling back from exclusive to shared.
// It returns the mode in use, or the requested mode and the error.
func (p *AudioPlayer) openOutput(mode, deviceID string) (string, error) {
	device, err := p.openDevice(mode, deviceID)
	if err != nil && mode == "exclusive" {
		if shared, sharedErr := p.openDevice("shared", deviceID); sharedErr == nil {
			p.device = shared
			p.outputRunning = true
			return "shared", nil
		}
	}
	if err != nil {
		return mode, err
	}
	p.device = device
	p.outputRunning = true
	return mode, nil
}

// suspendableOutput is implemented by WASAPI's malgo device. Other output
// backends may opt out without changing playback semantics.
type suspendableOutput interface {
	Start() error
	Stop() error
}

// SuspendIdleOutput runs from the service's existing periodic state check.
// Never stop/start a driver under mu: the driver may wait for render to exit.
func (p *AudioPlayer) SuspendIdleOutput() {
	p.deviceMu.Lock()
	defer p.deviceMu.Unlock()
	if !p.outputRunning {
		return
	}
	device, ok := p.device.(suspendableOutput)
	if !ok {
		return
	}
	p.mu.Lock()
	playing := p.playing
	p.mu.Unlock()
	if playing {
		return
	}
	if err := device.Stop(); err == nil {
		p.outputRunning = false
	}
}

// wakeOutputLocked is called before committing a play/resume transition.
// deviceMu is held by the caller, not mu.
func (p *AudioPlayer) wakeOutputLocked() error {
	if p.outputRunning {
		return nil
	}
	device, ok := p.device.(suspendableOutput)
	if !ok {
		return nil
	}
	if err := device.Start(); err != nil {
		p.mu.Lock()
		p.ready = false
		p.lastErr = "No se pudo reanudar la salida de audio: " + err.Error()
		p.mu.Unlock()
		return err
	}
	p.outputRunning = true
	p.mu.Lock()
	p.ready = true
	p.lastErr = ""
	p.mu.Unlock()
	return nil
}

func (p *AudioPlayer) Devices() []AudioDevice {
	p.deviceMu.Lock()
	defer p.deviceMu.Unlock()
	if p.ctx == nil {
		return []AudioDevice{}
	}
	devices, err := p.ctx.Devices(malgo.Playback)
	if err != nil {
		return []AudioDevice{}
	}
	result := make([]AudioDevice, 0, len(devices))
	for _, device := range devices {
		result = append(result, AudioDevice{ID: device.ID.String(), Name: device.Name(), Default: device.IsDefault == 1})
	}
	return result
}

// openWASAPIDevice starts a WASAPI output. The caller holds deviceMu.
func (p *AudioPlayer) openWASAPIDevice(mode, deviceID string) (OutputDevice, error) {
	if p.ctx == nil {
		ctx, err := malgo.InitContext([]malgo.Backend{malgo.BackendWasapi}, malgo.ContextConfig{}, nil)
		if err != nil {
			return nil, err
		}
		p.ctx = ctx
	}
	config := malgo.DefaultDeviceConfig(malgo.Playback)
	config.Playback.Format = malgo.FormatF32
	config.Playback.Channels = outputChannels
	config.SampleRate = outputSampleRate
	if deviceID != "" {
		id, err := malgo.ParseDeviceID(deviceID)
		if err != nil {
			return nil, fmt.Errorf("identificador de dispositivo inválido: %w", err)
		}
		config.Playback.DeviceID = unsafe.Pointer(&id)
	}
	if mode == "exclusive" {
		config.Playback.ShareMode = malgo.Exclusive
	} else {
		config.Playback.ShareMode = malgo.Shared
	}
	device, err := malgo.InitDevice(p.ctx.Context, config, malgo.DeviceCallbacks{Data: p.render})
	if err != nil {
		return nil, err
	}
	if err := device.Start(); err != nil {
		device.Uninit()
		return nil, err
	}
	return device, nil
}

// OutputRunning reports the actual device state, distinct from logical readiness.
func (p *AudioPlayer) OutputRunning() bool {
	p.deviceMu.Lock()
	defer p.deviceMu.Unlock()
	return p.outputRunning
}
