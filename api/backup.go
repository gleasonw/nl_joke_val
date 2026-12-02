package main

// Weekly logical backup of the Postgres/TimescaleDB database to S3 (or any
// S3-compatible store, e.g. a Railway bucket).
//
// The dump is produced with `pg_dump -Fc` (custom format) and streamed straight
// into a multipart S3 upload, so memory use stays bounded by the part size no
// matter how big the database is. pg_dump must be the same major version as the
// server (Postgres 16) or newer; the api Dockerfile installs postgresql16-client.
//
// Restoring a TimescaleDB dump (into a server with the same TimescaleDB
// version, 2.13.x at time of writing):
//
//	CREATE DATABASE restored;  -- then, connected to it:
//	CREATE EXTENSION IF NOT EXISTS timescaledb;
//	SELECT timescaledb_pre_restore();
//	-- shell: pg_restore -Fc -d "<url of restored db>" <backup>.dump
//	SELECT timescaledb_post_restore();
//
// Expect some "circular foreign-key" warnings from pg_dump on the Timescale
// catalog; they are harmless.
//
// Configuration (env). In production these point at the Railway bucket
// "db-backups" via reference variables (${{db-backups.BUCKET}} etc.), with
// AWS_REGION=auto:
//
//	AWS_S3_BUCKET              bucket to write to (backups are skipped if unset)
//	AWS_ACCESS_KEY_ID          credentials (standard AWS SDK chain)
//	AWS_SECRET_ACCESS_KEY
//	AWS_REGION                 e.g. us-east-1, or "auto" for some S3-compatible stores
//	AWS_ENDPOINT_URL_S3        optional custom endpoint for S3-compatible stores
//	AWS_S3_FORCE_PATH_STYLE    optional, "true" to use path-style addressing

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	backupFrequency = 7 * 24 * time.Hour
	backupKeyPrefix = "backups/"
	backupPartSize  = 32 * 1024 * 1024 // 32 MiB parts -> up to ~320 GB per dump
)

func doRegularBackup() {
	bucket := instance.S3Bucket
	if bucket == "" {
		log.Println("AWS_S3_BUCKET not set; database backups are disabled")
		return
	}
	ctx := context.Background()

	client, err := newS3Client(ctx)
	if err != nil {
		log.Printf("Backups disabled: %v", err)
		return
	}

	// Don't take a fresh multi-GB dump on every deploy: wait out the remainder
	// of the interval since the most recent backup, if there is one.
	if last, err := latestBackupTime(ctx, client, bucket); err != nil {
		log.Printf("Could not list existing backups (backing up now): %v", err)
	} else if !last.IsZero() {
		if wait := time.Until(last.Add(backupFrequency)); wait > 0 {
			log.Printf("Last backup at %v; next backup in %v", last.Format(time.RFC3339), wait.Round(time.Minute))
			time.Sleep(wait)
		}
	}

	for {
		if err := performBackup(ctx, client, bucket, instance.DatabaseUrl); err != nil {
			log.Printf("Backup failed: %v", err)
		}
		time.Sleep(backupFrequency)
	}
}

func newS3Client(ctx context.Context) (*s3.Client, error) {
	awsCfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}
	pathStyle := strings.EqualFold(os.Getenv("AWS_S3_FORCE_PATH_STYLE"), "true")
	return s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = pathStyle
	}), nil
}

func latestBackupTime(ctx context.Context, client *s3.Client, bucket string) (time.Time, error) {
	var latest time.Time
	p := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
		Prefix: aws.String(backupKeyPrefix),
	})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return time.Time{}, err
		}
		for _, obj := range page.Contents {
			if obj.LastModified != nil && obj.LastModified.After(latest) {
				latest = *obj.LastModified
			}
		}
	}
	return latest, nil
}

// dumpReader reads pg_dump's stdout and, at EOF, waits for the process. If
// pg_dump exited non-zero the error is returned instead of io.EOF, which makes
// the uploader abort the multipart upload rather than store a truncated dump.
type dumpReader struct {
	r       io.Reader
	cmd     *exec.Cmd
	stderr  *bytes.Buffer
	n       int64
	lastLog time.Time
}

func (d *dumpReader) Read(p []byte) (int, error) {
	n, err := d.r.Read(p)
	d.n += int64(n)
	if time.Since(d.lastLog) > 30*time.Second {
		log.Printf("Backup progress: %.1f MB dumped", float64(d.n)/1024/1024)
		d.lastLog = time.Now()
	}
	if errors.Is(err, io.EOF) {
		if werr := d.cmd.Wait(); werr != nil {
			return n, fmt.Errorf("pg_dump failed: %v: %s", werr, strings.TrimSpace(d.stderr.String()))
		}
	}
	return n, err
}

func performBackup(ctx context.Context, client *s3.Client, bucket, databaseURL string) error {
	start := time.Now()
	key := fmt.Sprintf("%s%s.dump", backupKeyPrefix, start.UTC().Format("2006-01-02T15-04-05Z"))
	log.Printf("Starting backup to s3://%s/%s", bucket, key)

	cmd := exec.CommandContext(ctx, "pg_dump", "--format=custom", "--no-owner", "--no-privileges", "--dbname", databaseURL)
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start pg_dump: %w", err)
	}
	body := &dumpReader{r: stdout, cmd: cmd, stderr: stderr, lastLog: time.Now()}

	uploader := manager.NewUploader(client, func(u *manager.Uploader) {
		u.PartSize = backupPartSize
		u.Concurrency = 2
	})
	_, err = uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   body,
	})
	if err != nil {
		// Make sure pg_dump doesn't linger if the upload failed first.
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
		return fmt.Errorf("upload failed: %w", err)
	}

	log.Printf("Backup completed successfully: s3://%s/%s (%.1f MB in %v)",
		bucket, key, float64(body.n)/1024/1024, time.Since(start).Round(time.Second))
	return nil
}
