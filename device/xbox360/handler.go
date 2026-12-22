package xbox360

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"

	"github.com/Alia5/VIIPER/device"
	"github.com/Alia5/VIIPER/internal/server/api"
	"github.com/Alia5/VIIPER/usb"
	"github.com/Alia5/VIIPER/viiperclient"
)

var TypeName = viiperclient.DeviceType[Xbox360CreateOptions]{
	Name: "xbox360",
}

func init() {
	api.RegisterDevice(TypeName.Name, &handler{})
}

type handler struct{}

func (h *handler) CreateDevice(ctx context.Context, o *device.CreateOptions) (usb.Device, error) {
	return New(ctx, o)
}

func (h *handler) StreamHandler() api.StreamHandlerFunc {
	return func(conn net.Conn, devPtr *usb.Device, logger *slog.Logger) error {
		if devPtr == nil || *devPtr == nil {
			return fmt.Errorf("nil device")
		}
		xdev, ok := (*devPtr).(*Xbox360)
		if !ok {
			return fmt.Errorf("device is not xbox360")
		}

		enqueue, stopFeedback := api.StartFeedbackWriter(xdev.ctx, conn, logger)
		defer stopFeedback()
		clearOutputCallback := xdev.SetOutputCallback(func(feedback XRumbleState) {
			data, err := feedback.MarshalBinary()
			if err != nil {
				logger.Error("failed to marshal feedback", "error", err)
				return
			}
			enqueue(data)
		})
		defer clearOutputCallback()

		buf := make([]byte, 20)
		for {
			if _, err := io.ReadFull(conn, buf); err != nil {
				if err == io.EOF {
					logger.Info("client disconnected")
					return nil
				}
				return fmt.Errorf("read input state: %w", err)
			}

			var state InputState
			if err := state.UnmarshalBinary(buf); err != nil {
				return fmt.Errorf("unmarshal input state: %w", err)
			}
			xdev.UpdateInputState(state)
		}
	}
}

func (h *handler) UpdateMetaState(meta string, dev *usb.Device) error {
	return nil
}
