package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatalf("watermark: %v", err)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: watermark preview -urls FILE -out DIR | apply [-write] | restore [-write]")
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	urls := flags.String("urls", "", "preview: file with one public image URL per line")
	out := flags.String("out", "", "preview: local output directory")
	write := flags.Bool("write", false, "apply/restore: change R2; without it nothing is written")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if args[0] == "preview" {
		return preview(ctx, *urls, *out, log.Printf)
	}
	action, ok := map[string]func(context.Context, bucket, bucket, bool, func(string, ...any)) error{"apply": apply, "restore": restore}[args[0]]
	if !ok {
		return fmt.Errorf("unknown command %q", args[0])
	}
	public, err := r2FromEnv("R2_BUCKET_NAME", "R2_ACCESS_KEY_ID", "R2_SECRET_ACCESS_KEY")
	if err != nil {
		return err
	}
	private, err := r2FromEnv("R2_PRIVATE_BUCKET_NAME", "R2_PRIVATE_ACCESS_KEY_ID", "R2_PRIVATE_SECRET_ACCESS_KEY")
	if err != nil {
		return err
	}
	if public.name == private.name {
		return fmt.Errorf("private bucket is the public bucket")
	}
	if err := action(ctx, public, private, *write, log.Printf); err != nil {
		return err
	}
	if !*write {
		log.Print("dry run: nothing was written, add -write to change R2")
	}
	return nil
}
