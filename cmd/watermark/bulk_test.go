package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"slices"
	"strings"
	"testing"
)

type memory struct {
	objects map[string][]byte
	failPut bool
}

func (m *memory) List(_ context.Context, prefix string) ([]string, error) {
	var keys []string
	for key := range m.objects {
		if strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys, nil
}

func (m *memory) Get(_ context.Context, key string) ([]byte, string, bool, error) {
	data, found := m.objects[key]
	return data, "image/png", found, nil
}

func (m *memory) Put(_ context.Context, key, _ string, data []byte) error {
	if m.failPut {
		return errors.New("put refused")
	}
	m.objects[key] = data
	return nil
}

func photo() []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 800, 600))); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func silent(string, ...any) {}

func buckets() (*memory, *memory) {
	return &memory{objects: map[string][]byte{"projects/a.png": photo(), "products/b.png": photo()}}, &memory{objects: map[string][]byte{}}
}

func TestApplyWithoutWriteTouchesNothing(t *testing.T) {
	public, private := buckets()
	if err := apply(context.Background(), public, private, false, silent); err != nil {
		t.Fatal(err)
	}
	if len(private.objects) != 0 || !bytes.Equal(public.objects["projects/a.png"], photo()) {
		t.Fatal("dry run wrote something")
	}
}

func TestApplyTwiceStampsOnceAndRestoreBringsOriginalsBack(t *testing.T) {
	public, private := buckets()
	ctx := context.Background()
	if err := apply(ctx, public, private, true, silent); err != nil {
		t.Fatal(err)
	}
	once := public.objects["projects/a.png"]
	if bytes.Equal(once, photo()) || !bytes.Equal(private.objects["originals/projects/a.png"], photo()) {
		t.Fatal("want a stamped public object and the untouched original in the private bucket")
	}
	if !bytes.Equal(public.objects["products/b.png"], photo()) {
		t.Fatal("product photo changed")
	}
	if err := apply(ctx, public, private, true, silent); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(public.objects["projects/a.png"], once) {
		t.Fatal("second run stamped a stamped photo")
	}
	if err := restore(ctx, public, private, true, silent); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(public.objects["projects/a.png"], photo()) {
		t.Fatal("restore did not bring the original back")
	}
}

func TestApplyKeepsThePublicPhotoWhenTheOriginalCannotBeSaved(t *testing.T) {
	public, private := buckets()
	private.failPut = true
	if err := apply(context.Background(), public, private, true, silent); err == nil {
		t.Fatal("want an error")
	}
	if !bytes.Equal(public.objects["projects/a.png"], photo()) {
		t.Fatal("public photo changed without a saved original")
	}
}

func TestRestoreNeverBringsBackAPhotoThatIsNoLongerPublic(t *testing.T) {
	public, private := buckets()
	private.objects["originals/projects/removed.png"] = photo()
	if err := restore(context.Background(), public, private, true, silent); err != nil {
		t.Fatal(err)
	}
	if _, found := public.objects["projects/removed.png"]; found {
		t.Fatal("restore published a removed photo")
	}
}
