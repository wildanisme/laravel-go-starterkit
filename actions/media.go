package actions

import (
	"context"
	"encoding/binary"
	"image"
	_ "image/gif" // registers GIF for image.DecodeConfig
	_ "image/jpeg"
	_ "image/png"
	"io"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/settings"
)

// MediaTypes are the files the media library takes. SVG and HTML are left
// out on purpose: served from the site's own address, they can run
// scripts.
var MediaTypes = []string{
	"png", "jpg", "webp", "gif", "ico",
	"pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "odt", "ods", "odp", "txt", "csv",
	"mp3", "mp4", "zip",
}

// MaxMediaKB is the largest file the media library takes, in kilobytes.
const MaxMediaKB = 20 * 1024

// StoreMedia puts an upload on the media disk, the bucket while one is
// connected, under a folder per month, and records it in the library. If
// the record can't be saved, the file is removed again.
func StoreMedia(ctx context.Context, upload *web.Upload) (models.Media, error) {
	disk, name, err := MediaDisk(ctx)
	if err != nil {
		return models.Media{}, err
	}
	path, err := upload.Store(ctx, disk, "media/"+time.Now().Format("2006/01"))
	if err != nil {
		return models.Media{}, err
	}

	media := models.Media{
		Disk: name, Path: path, Name: upload.Name, MimeType: upload.ContentType(), Size: upload.Size,
	}
	if media.IsImage() {
		media.Width, media.Height = dimensions(upload)
	}
	if err := model.Create(ctx, &media); err != nil {
		_ = disk.Delete(ctx, path)

		return models.Media{}, err
	}

	return media, nil
}

// dimensions reads an image's size in pixels from its header, or nil when
// it can't tell.
func dimensions(upload *web.Upload) (*int, *int) {
	file, err := upload.Open()
	if err != nil {
		return nil, nil
	}
	defer file.Close()

	if config, _, err := image.DecodeConfig(file); err == nil {
		return &config.Width, &config.Height
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, nil
	}

	return webpDimensions(file)
}

// webpDimensions reads the canvas size from a WebP header, in each of the
// format's three kinds: lossy (VP8), lossless (VP8L), and extended (VP8X).
func webpDimensions(r io.Reader) (*int, *int) {
	header := make([]byte, 30)
	if _, err := io.ReadFull(r, header); err != nil || string(header[0:4]) != "RIFF" || string(header[8:12]) != "WEBP" {
		return nil, nil
	}

	var width, height int
	switch string(header[12:16]) {
	case "VP8 ":
		width = int(binary.LittleEndian.Uint16(header[26:28]) & 0x3fff)
		height = int(binary.LittleEndian.Uint16(header[28:30]) & 0x3fff)
	case "VP8L":
		bits := binary.LittleEndian.Uint32(header[21:25])
		width = int(bits&0x3fff) + 1
		height = int(bits>>14&0x3fff) + 1
	case "VP8X":
		width = int(uint32(header[24])|uint32(header[25])<<8|uint32(header[26])<<16) + 1
		height = int(uint32(header[27])|uint32(header[28])<<8|uint32(header[29])<<16) + 1
	default:
		return nil, nil
	}

	return &width, &height
}

// MediaURLs fills in each file's current URL, which expires for a private
// bucket, and its lasting link, made absolute for pasting elsewhere.
func MediaURLs(ctx context.Context, media []models.Media) error {
	base := strings.TrimSuffix(config.From(ctx).App.URL, "/")
	for i := range media {
		url, err := FileURL(ctx, media[i].Disk, media[i].Path)
		if err != nil {
			return err
		}
		media[i].URL = url
		media[i].Link = base + media[i].LinkPath()
	}

	return nil
}

// MoveMedia copies a file to the disk named to, points its record there,
// and then removes the original, so the file is reachable at every step.
// Settings that use the file, such as the site's logo, follow it.
func MoveMedia(ctx context.Context, media *models.Media, to string) error {
	if media.Disk == to {
		return nil
	}
	from, err := Disk(ctx, media.Disk)
	if err != nil {
		return err
	}
	target, err := Disk(ctx, to)
	if err != nil {
		return err
	}

	file, err := from.ReadStream(ctx, media.Path)
	if err != nil {
		return err
	}
	err = target.WriteStream(ctx, media.Path, file)
	file.Close()
	if err != nil {
		return err
	}

	if err := model.Update(ctx, media, db.Values{"disk": to}); err != nil {
		_ = target.Delete(ctx, media.Path)

		return err
	}
	if err := followMovedFile(ctx, media); err != nil {
		return err
	}

	return from.Delete(ctx, media.Path)
}

// followMovedFile points the identity settings at a file's new disk.
func followMovedFile(ctx context.Context, media *models.Media) error {
	identity, err := Settings[settings.Identity](ctx)
	if err != nil {
		return err
	}

	changed := false
	for _, file := range []*settings.File{&identity.Logo, &identity.LogoDark, &identity.Favicon} {
		if file.MediaID == media.ID && file.Disk != media.Disk {
			file.Disk, changed = media.Disk, true
		}
	}
	if !changed {
		return nil
	}

	return SaveSettings(ctx, identity)
}
