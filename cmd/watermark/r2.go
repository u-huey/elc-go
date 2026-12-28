package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type r2Bucket struct {
	client *s3.Client
	name   string
}

func r2FromEnv(bucketVar, keyVar, secretVar string) (r2Bucket, error) {
	values := map[string]string{}
	for _, name := range []string{"R2_ACCOUNT_ID", bucketVar, keyVar, secretVar} {
		if values[name] = os.Getenv(name); values[name] == "" {
			return r2Bucket{}, fmt.Errorf("%s is not set", name)
		}
	}
	endpoint := os.Getenv("R2_PRIVATE_ENDPOINT")
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.r2.cloudflarestorage.com", values["R2_ACCOUNT_ID"])
	}
	client := s3.New(s3.Options{
		Region:       "auto",
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(values[keyVar], values[secretVar], ""),
		UsePathStyle: true,
	})
	return r2Bucket{client: client, name: values[bucketVar]}, nil
}

func (b r2Bucket) List(ctx context.Context, prefix string) ([]string, error) {
	var keys []string
	pages := s3.NewListObjectsV2Paginator(b.client, &s3.ListObjectsV2Input{Bucket: aws.String(b.name), Prefix: aws.String(prefix)})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list %s: %w", prefix, err)
		}
		for _, object := range page.Contents {
			keys = append(keys, aws.ToString(object.Key))
		}
	}
	return keys, nil
}

func (b r2Bucket) Get(ctx context.Context, key string) ([]byte, string, bool, error) {
	out, err := b.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(b.name), Key: aws.String(key)})
	var missing *types.NoSuchKey
	if errors.As(err, &missing) {
		return nil, "", false, nil
	}
	if err != nil {
		return nil, "", false, err
	}
	defer out.Body.Close()
	data, err := io.ReadAll(out.Body)
	return data, aws.ToString(out.ContentType), err == nil, err
}

func (b r2Bucket) Put(ctx context.Context, key, contentType string, data []byte) error {
	_, err := b.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(b.name),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	return err
}
