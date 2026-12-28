package presentation

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/u-huey/elc-go/internal/upload/domain"
)

type published map[string][]byte

func (p published) Upload(_ context.Context, folder, filename, _ string, content io.Reader) (string, error) {
	data, err := io.ReadAll(content)
	p[folder+"/"+filename] = data
	return "https://img.test/" + folder + "/" + filename, err
}

type saved struct {
	domain.FileStore
	objects map[string][]byte
	fail    bool
}

func (s *saved) Put(_ context.Context, key, _ string, body io.ReadSeeker) error {
	if s.fail {
		return errors.New("put refused")
	}
	data, err := io.ReadAll(body)
	s.objects[key] = data
	return err
}

type noCrops struct{}

func (noCrops) GenerateCropVariants(io.Reader) (map[string][]byte, error) { return nil, nil }

func photo() []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 800, 600))); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func send(t *testing.T, originals *saved, folder string, data []byte) (int, published) {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	_ = form.WriteField("folder", folder)
	part, err := form.CreatePart(textproto.MIMEHeader{"Content-Disposition": {`form-data; name="file"; filename="a.png"`}, "Content-Type": {"image/png"}})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(data)
	_ = form.Close()
	request := httptest.NewRequest(http.MethodPost, "/uploads", &body)
	request.Header.Set("Content-Type", form.FormDataContentType())
	response := httptest.NewRecorder()
	public := published{}
	NewUploadHandler(public, noCrops{}, originals).Upload(response, request)
	return response.Code, public
}

func only(t *testing.T, objects map[string][]byte) (string, []byte) {
	t.Helper()
	if len(objects) != 1 {
		t.Fatalf("got %d objects, want 1", len(objects))
	}
	for key, data := range objects {
		return key, data
	}
	return "", nil
}

func TestProjectPhotoIsPublishedStampedAndKeptPrivately(t *testing.T) {
	originals := &saved{objects: map[string][]byte{}}
	code, public := send(t, originals, "projects", photo())
	if code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	key, shown := only(t, public)
	savedKey, original := only(t, originals.objects)
	if !strings.HasPrefix(key, "projects/") || savedKey != "originals/"+key {
		t.Fatalf("public %q, original %q", key, savedKey)
	}
	if bytes.Equal(shown, photo()) || !bytes.Equal(original, photo()) {
		t.Fatal("want the public photo stamped and the saved original untouched")
	}
}

func TestOtherFoldersAreNotStamped(t *testing.T) {
	originals := &saved{objects: map[string][]byte{}}
	_, public := send(t, originals, "news", photo())
	if _, shown := only(t, public); !bytes.Equal(shown, photo()) || len(originals.objects) != 0 {
		t.Fatal("only project photos are stamped")
	}
}

func TestNothingIsPublishedWhenTheOriginalCannotBeKept(t *testing.T) {
	code, public := send(t, &saved{fail: true}, "projects", photo())
	if code != http.StatusInternalServerError || len(public) != 0 {
		t.Fatalf("status %d, %d published", code, len(public))
	}
}

func TestUnreadableProjectPhotoIsRefused(t *testing.T) {
	code, public := send(t, &saved{objects: map[string][]byte{}}, "projects", []byte("not an image"))
	if code != http.StatusBadRequest || len(public) != 0 {
		t.Fatalf("status %d, %d published", code, len(public))
	}
}
