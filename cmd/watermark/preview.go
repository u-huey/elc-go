package main

import (
	"bufio"
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/u-huey/elc-go/internal/platform/watermark"
)

func preview(ctx context.Context, listFile, out string, logf func(string, ...any)) error {
	list, err := os.Open(listFile)
	if err != nil {
		return err
	}
	defer list.Close()
	for _, dir := range []string{"before", "after"} {
		if err := os.MkdirAll(filepath.Join(out, dir), 0o755); err != nil {
			return err
		}
	}
	urls, err := readLines(list)
	if err != nil {
		return err
	}
	rows := make([]row, len(urls))
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(8)
	for i, url := range urls {
		group.Go(func() error {
			done, err := stampOne(ctx, url, out)
			if err != nil {
				return fmt.Errorf("%s: %w", url, err)
			}
			rows[i] = done
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}
	var bytesBefore, bytesAfter int
	var figures strings.Builder
	for _, r := range rows {
		bytesBefore, bytesAfter = bytesBefore+r.before, bytesAfter+r.after
		fmt.Fprintf(&figures, `<figure><a href="before/%[1]s"><img loading="lazy" src="before/%[1]s"></a><a href="after/%[1]s"><img loading="lazy" src="after/%[1]s"></a><figcaption>%[1]s · %[2]d KB → %[3]d KB</figcaption></figure>`, html.EscapeString(r.name), r.before/1024, r.after/1024)
	}
	head := fmt.Sprintf(`<!doctype html><meta charset="utf-8"><title>Xem thử</title><style>body{font:14px system-ui;margin:16px}figure{display:grid;grid-template-columns:1fr 1fr;gap:8px;margin:0 0 24px}img{width:100%%}figcaption{grid-column:1/-1}</style><p>Trái: trước. Phải: sau. %d ảnh, %.1f MB → %.1f MB</p>`, len(rows), float64(bytesBefore)/1e6, float64(bytesAfter)/1e6)
	logf("%d images, %d -> %d bytes", len(rows), bytesBefore, bytesAfter)
	return os.WriteFile(filepath.Join(out, "index.html"), []byte(head+figures.String()), 0o644)
}

type row struct {
	name          string
	before, after int
}

func readLines(source io.Reader) ([]string, error) {
	var lines []string
	scanner := bufio.NewScanner(source)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" {
			lines = append(lines, line)
		}
	}
	return lines, scanner.Err()
}

func stampOne(ctx context.Context, url, out string) (row, error) {
	name := path.Base(url)
	original, err := cached(ctx, url, filepath.Join(out, "before", name))
	if err != nil {
		return row{}, err
	}
	stamped, err := watermark.Stamp(original)
	if err != nil {
		return row{}, err
	}
	return row{name, len(original), len(stamped)}, os.WriteFile(filepath.Join(out, "after", name), stamped, 0o644)
}

func cached(ctx context.Context, url, file string) ([]byte, error) {
	if data, err := os.ReadFile(file); err == nil {
		return data, nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", response.StatusCode)
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	return data, os.WriteFile(file, data, 0o644)
}
