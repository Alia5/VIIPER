// Package xbox360 provides an Xbox 360 controller device implementation.
package xbox360

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/Alia5/VIIPER/device"
	usbserver "github.com/Alia5/VIIPER/internal/server/usb"
	"github.com/Alia5/VIIPER/usb"
	"github.com/Alia5/VIIPER/usbip"
)

type Xbox360 struct {
	ctx context.Context

	tick       uint64
	mtx        sync.Mutex
	inputState InputState
	rumbleFunc func(XRumbleState)
	descriptor usb.Descriptor
}

type Xbox360CreateOptions struct {
	SubType *uint8 `json:"subType"`
}

// New returns a new Xbox360 device.
func New(ctx context.Context, o *device.CreateOptions) (*Xbox360, error) {
	d := &Xbox360{
		ctx:        ctx,
		descriptor: MakeDescriptor(),
	}
	if o != nil {
		if o.IDVendor != nil {
			d.descriptor.Device.IDVendor = *o.IDVendor
		}
		if o.IDProduct != nil {
			d.descriptor.Device.IDProduct = *o.IDProduct
		}
		if o.DeviceSpecific != "" {
			var args Xbox360CreateOptions
			err := json.Unmarshal([]byte(o.DeviceSpecific), &args)
			if err != nil {
				return nil, fmt.Errorf("invalid JSON payload: %w", err)
			}
			if args.SubType != nil {
				d.descriptor.Interfaces[0].ClassDescriptors[0].Payload[2] = *args.SubType
			}
		}
	}
	d.inputState = *NewInputState()
	return d, nil
}

// SetRumbleCallback sets a callback that will be invoked when rumble commands arrive.
func (x *Xbox360) SetRumbleCallback(f func(XRumbleState)) {
	x.rumbleFunc = f
}

// UpdateInputState updates the device's current input state (thread-safe).
func (x *Xbox360) UpdateInputState(state InputState) {
	x.mtx.Lock()
	x.inputState = state
	x.mtx.Unlock()
	usbserver.NotifyReport(x, 0x81)
}

// HandleTransfer implements interrupt IN/OUT for Xbox360.
func (x *Xbox360) HandleTransfer(ctx context.Context, ep uint32, dir uint32, out []byte) []byte {
	if dir == usbip.DirIn {
		switch ep {
		case 1: // 0x81 - main input reports
			atomic.AddUint64(&x.tick, 1)
			x.mtx.Lock()
			st := x.inputState
			x.mtx.Unlock()
			return st.BuildReport()
		default:
			return nil
		}
	}
	if dir == usbip.DirOut && ep == 1 {
		// Host->Device output reports used by the wired Xbox 360 controller include
		// an 8-byte rumble packet: [0]=ReportID(0x00), [1]=Len(0x08), [2]=Reserved/Status(0x00),
		// [3]=Left (low-frequency/large) motor 0-255, [4]=Right (high-frequency/small) motor 0-255,
		// [5..7]=Reserved (often 0x00).
		// Some other outbound reports (e.g. LED control) use different IDs/lengths; we ignore those here.
		if len(out) >= 8 && out[0] == 0x00 && out[1] == 0x08 {
			rumble := XRumbleState{
				LeftMotor:  out[3], // big / low-frequency motor
				RightMotor: out[4], // small / high-frequency motor
			}
			if x.rumbleFunc != nil {
				x.rumbleFunc(rumble)
			}
		}
	}
	return nil
}

func MakeDescriptor() usb.Descriptor {
	return usb.Descriptor{
		Device: usb.DeviceDescriptor{
			BcdUSB:             0x0200,
			BDeviceClass:       0xff,
			BDeviceSubClass:    0xff,
			BDeviceProtocol:    0xff,
			BMaxPacketSize0:    0x08,
			IDVendor:           0x045e,
			IDProduct:          0x028e,
			BcdDevice:          0x0114,
			IManufacturer:      0x01,
			IProduct:           0x02,
			ISerialNumber:      0x03,
			BNumConfigurations: 0x01,
			Speed:              2, // Full speed
		},
		Interfaces: []usb.InterfaceConfig{
			// Interface 0: ff/5d/01 with 2 interrupt endpoints
			{
				Descriptor: usb.InterfaceDescriptor{
					BInterfaceNumber:   0x00,
					BAlternateSetting:  0x00,
					BNumEndpoints:      0x02,
					BInterfaceClass:    0xff,
					BInterfaceSubClass: 0x5d,
					BInterfaceProtocol: 0x01,
					IInterface:         0x00,
				},
				ClassDescriptors: []usb.ClassSpecificDescriptor{
					{
						DescriptorType: 0x21,
						Payload:        usb.Data{0x00, 0x01, 0x01, 0x25, 0x81, 0x14, 0x00, 0x00, 0x00, 0x00, 0x13, 0x01, 0x08, 0x00, 0x00},
					},
				},
				Endpoints: []usb.EndpointDescriptor{
					{BEndpointAddress: 0x81, BMAttributes: 0x03, WMaxPacketSize: 0x0020, BInterval: 0x04},
					{BEndpointAddress: 0x01, BMAttributes: 0x03, WMaxPacketSize: 0x0020, BInterval: 0x08},
				},
			},
			// Interface 1: ff/5d/03 with 4 interrupt endpoints
			{
				Descriptor: usb.InterfaceDescriptor{
					BInterfaceNumber:   0x01,
					BAlternateSetting:  0x00,
					BNumEndpoints:      0x04,
					BInterfaceClass:    0xff,
					BInterfaceSubClass: 0x5d,
					BInterfaceProtocol: 0x03,
					IInterface:         0x00,
				},
				ClassDescriptors: []usb.ClassSpecificDescriptor{
					{
						DescriptorType: 0x21,
						Payload:        usb.Data{0x00, 0x01, 0x01, 0x01, 0x82, 0x40, 0x01, 0x02, 0x20, 0x16, 0x83, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x16, 0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
					},
				},
				Endpoints: []usb.EndpointDescriptor{
					{BEndpointAddress: 0x82, BMAttributes: 0x03, WMaxPacketSize: 0x0020, BInterval: 0x02},
					{BEndpointAddress: 0x02, BMAttributes: 0x03, WMaxPacketSize: 0x0020, BInterval: 0x04},
					{BEndpointAddress: 0x83, BMAttributes: 0x03, WMaxPacketSize: 0x0020, BInterval: 0x40},
					{BEndpointAddress: 0x03, BMAttributes: 0x03, WMaxPacketSize: 0x0020, BInterval: 0x10},
				},
			},
			// Interface 2: ff/5d/02 with 1 interrupt endpoint
			{
				Descriptor: usb.InterfaceDescriptor{
					BInterfaceNumber:   0x02,
					BAlternateSetting:  0x00,
					BNumEndpoints:      0x01,
					BInterfaceClass:    0xff,
					BInterfaceSubClass: 0x5d,
					BInterfaceProtocol: 0x02,
					IInterface:         0x00,
				},
				ClassDescriptors: []usb.ClassSpecificDescriptor{
					{
						DescriptorType: 0x21,
						Payload:        usb.Data{0x00, 0x01, 0x01, 0x22, 0x84, 0x07, 0x00},
					},
				},
				Endpoints: []usb.EndpointDescriptor{
					{
						BEndpointAddress: 0x84,
						BMAttributes:     0x03,
						WMaxPacketSize:   0x0020,
						BInterval:        0x10,
					},
				},
			},
			// Interface 3: ff/fd/13 with vendor-specific descriptor
			{
				Descriptor: usb.InterfaceDescriptor{
					BInterfaceNumber:   0x03,
					BAlternateSetting:  0x00,
					BNumEndpoints:      0x00,
					BInterfaceClass:    0xff,
					BInterfaceSubClass: 0xfd,
					BInterfaceProtocol: 0x13,
					IInterface:         0x04,
				},
				ClassDescriptors: []usb.ClassSpecificDescriptor{
					{DescriptorType: 0x41, Payload: usb.Data{0x00, 0x01, 0x01, 0x03}},
				},
			},
		},
		Strings: map[uint8]string{
			0: "\u0409", // LangID: en-US (0x0409)
			1: "©Microsoft Corporation",
			2: "VIIPER Controller", //"Controller",
			3: "296013F",
		},
	}
}

func (x *Xbox360) GetDescriptor() *usb.Descriptor {
	return &x.descriptor
}

func (x *Xbox360) GetDeviceSpecificArgs() map[string]any {
	return map[string]any{"subType": x.descriptor.Interfaces[0].ClassDescriptors[0].Payload[2]}
}

func (x *Xbox360) HandleControl(bmRequestType, bRequest uint8, wValue, wIndex, wLength uint16, _ []byte) ([]byte, bool) {
	if bmRequestType == 0xC1 && bRequest == 0x01 && wValue == 0x0100 {
		subType := x.descriptor.Interfaces[0].ClassDescriptors[0].Payload[2]
		var extra [6]byte
		switch subType {
		case 0x01: // standard gamepad: vibration motor capabilities
			extra = [6]byte{0xFF, 0xFF, 0xFF, 0xFF, 0x00, 0x00}
		default: // drums, guitars, etc.: all extended bytes declared capable
			extra = [6]byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}
		}
		return []byte{
			0x00, 0x14, // report ID, size
			0xFF, 0xFF, // all buttons supported
			0xFF,       // LT
			0xFF,       // RT
			0xFF, 0x7F, // LX
			0xFF, 0x7F, // LY
			0xFF, 0x7F, // RX
			0xFF, 0x7F, // RY
			extra[0], extra[1], extra[2], extra[3], extra[4], extra[5],
		}, true
	}
	return nil, false
}
