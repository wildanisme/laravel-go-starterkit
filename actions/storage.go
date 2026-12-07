package actions

import (
	"context"
	"crypto/rand"
	"fmt"
	"sync"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/storage"

	"app/services"
	"app/settings"
)

const (
	// LocalDisk is where uploads go while no bucket is set up.
	LocalDisk = "public"
	// BucketDisk names the bucket from the storage settings.
	BucketDisk = "s3"
)

var buckets struct {
	sync.Mutex
	version string
	disk    *storage.Disk
}

// MediaDisk returns the disk new uploads go to, and its name to record
// with each file: the bucket from the storage settings once one is set up,
// otherwise the server's public disk.
func MediaDisk(ctx context.Context) (*storage.Disk, string, error) {
	current, err := Settings[settings.Storage](ctx)
	if err != nil {
		return nil, "", err
	}
	if !current.Enabled {
		return storage.Use(LocalDisk), LocalDisk, nil
	}

	disk, err := bucket(ctx)

	return disk, BucketDisk, err
}

// Disk returns the disk a file was stored on, by the name recorded with it.
func Disk(ctx context.Context, name string) (*storage.Disk, error) {
	if name == BucketDisk {
		return bucket(ctx)
	}

	return storage.Use(LocalDisk), nil
}

// bucket builds the bucket's disk once per settings version, rather than
// for every file.
func bucket(ctx context.Context) (*storage.Disk, error) {
	current, err := Settings[settings.Storage](ctx)
	if err != nil {
		return nil, err
	}
	version, _ := services.From(ctx).Settings.Version()

	buckets.Lock()
	defer buckets.Unlock()
	if buckets.disk != nil && buckets.version == version {
		return buckets.disk, nil
	}

	disk, err := BuildBucket(ctx, current)
	if err != nil {
		return nil, err
	}
	buckets.version, buckets.disk = version, disk

	return disk, nil
}

// BuildBucket makes the disk for s, whose secret key is encrypted.
func BuildBucket(ctx context.Context, s settings.Storage) (*storage.Disk, error) {
	secret, err := crypt.DecryptString(ctx, s.SecretKey)
	if err != nil {
		return nil, fmt.Errorf("storage: decrypt the secret key: %w", err)
	}

	return storage.Build(ctx, config.S3Disk{
		Bucket:      s.Bucket,
		Region:      s.Region,
		Endpoint:    s.Endpoint,
		PathStyle:   s.PathStyle,
		URL:         s.URL,
		Credentials: config.AWSCredentials{AccessKeyID: s.AccessKey, SecretAccessKey: secret},
	})
}

// CheckBucket writes, reads back, and deletes a small file, which proves
// the keys may do all three before any upload depends on them.
func CheckBucket(ctx context.Context, disk *storage.Disk) error {
	path := ".connection-check-" + rand.Text()
	want := []byte("ok")
	if err := disk.Put(ctx, path, want); err != nil {
		return err
	}
	got, err := disk.Get(ctx, path)
	if err != nil {
		return err
	}
	if string(got) != string(want) {
		return fmt.Errorf("the file read back differs from the one written")
	}

	return disk.Delete(ctx, path)
}

// FileURL links to a file on the named disk: a direct link, or one that
// expires when the file sits in a private bucket.
func FileURL(ctx context.Context, diskName, path string) (string, error) {
	disk, err := Disk(ctx, diskName)
	if err != nil {
		return "", err
	}
	if diskName == BucketDisk {
		current, err := Settings[settings.Storage](ctx)
		if err != nil {
			return "", err
		}
		if current.Private {
			return disk.TemporaryURL(ctx, path, time.Hour)
		}
	}

	return disk.URL(ctx, path)
}

// DeleteFile removes a file that is no longer used, by the name of the disk
// recorded with it. A file already gone is not an error.
func DeleteFile(ctx context.Context, diskName, path string) error {
	if path == "" {
		return nil
	}
	disk, err := Disk(ctx, diskName)
	if err != nil {
		return err
	}

	return disk.Delete(ctx, path)
}
