package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/actions"
	"app/audit"
	"app/models"
	"app/settings"
)

// MoveMedia moves the media library's files to the bucket from the storage
// settings, or back to the server, such as after connecting a bucket to a
// site that already has files. Each file is copied before its original is
// removed, so a stopped run leaves every file reachable; running it again
// carries on where it stopped.
type MoveMedia struct {
	to string
}

func (*MoveMedia) Name() string { return "media:move" }
func (*MoveMedia) Description() string {
	return "Move media library files to the bucket or back to this server"
}

func (m *MoveMedia) Flags(flags *flag.FlagSet) {
	flags.StringVar(&m.to, "to", "", "Where to move the files: s3 or local")
}

func (m *MoveMedia) Run(ctx context.Context, c *console.Console) error {
	var to string
	switch m.to {
	case "s3":
		to = actions.BucketDisk
		storage, err := actions.Settings[settings.Storage](ctx)
		if err != nil {
			return err
		}
		if !storage.Enabled {
			return errors.New("no bucket is connected: set one up in Site settings → Storage first")
		}
	case "local":
		to = actions.LocalDisk
	default:
		return errors.New("pass --to=s3 or --to=local")
	}

	files, err := model.Query[models.Media]().WhereNe("disk", to).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		c.Info("Every file is already there.")

		return nil
	}

	moved, failed := 0, 0
	// One audit entry stands for the run, rather than one per file.
	quiet := event.Muted(ctx)
	bar := c.Progress(len(files), "Moving files...")
	for i := range files {
		if err := actions.MoveMedia(quiet, &files[i], to); err != nil {
			c.Warn(fmt.Sprintf("Couldn't move %s (#%d): %v", files[i].Name, files[i].ID, err))
			failed++
		} else {
			moved++
		}
		bar.Advance(1)
	}
	bar.Finish(fmt.Sprintf("Moved %d files.", moved))

	if err := audit.Record(ctx, audit.Entry{
		Event: "moved",
		Type:  "media",
		New:   map[string]any{"to": to, "moved": moved, "failed": failed},
	}); err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("%d files couldn't be moved; run the command again to retry them", failed)
	}

	return nil
}
