package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/Alia5/VIIPER/internal/install"
	"github.com/Alia5/VIIPER/internal/server/api"
	"github.com/Alia5/VIIPER/meta"
	"github.com/Alia5/VIIPER/viiperclient"
)

func Update(start func() (updatingTo string, err error), restartViiper func()) api.HandlerFunc {
	return func(req *api.Request, res *api.Response, _ *slog.Logger) error {
		updatingTo, err := start()
		if errors.Is(err, install.ErrUpdateRunning) {
			return viiperclient.ErrConflict(err.Error())
		}
		if err != nil {
			return err
		}
		out, err := json.Marshal(viiperclient.UpdateResponse{
			Version:    meta.Version,
			UpdatingTo: updatingTo,
		})
		if err != nil {
			return err
		}
		res.JSON = string(out)
		if updatingTo != "" {
			context.AfterFunc(req.Ctx, restartViiper)
		}
		return nil
	}
}
