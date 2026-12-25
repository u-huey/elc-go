package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runBackup(t *testing.T, privateBucket string) (string, error) {
	t.Helper()
	base, bin := t.TempDir(), t.TempDir()
	log := filepath.Join(bin, "docker.log")
	env := "R2_ACCOUNT_ID=acct\nR2_BUCKET_NAME=public-images\nR2_ACCESS_KEY_ID=public-key\nR2_SECRET_ACCESS_KEY=public-secret\n" +
		"R2_PRIVATE_BUCKET_NAME=" + privateBucket + "\nR2_PRIVATE_ACCESS_KEY_ID=private-key\nR2_PRIVATE_SECRET_ACCESS_KEY=private-secret\n"
	fake := "#!/bin/sh\necho \"$@\" >> " + log + "\n[ \"$1\" = cp ] && : > \"$3\"\nexit 0\n"
	if err := os.WriteFile(filepath.Join(base, ".env"), []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(fake), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "backup-postgres.sh")
	cmd.Env = append(os.Environ(), "BASE_DIR="+base, "PATH="+bin+":"+os.Getenv("PATH"))
	err := cmd.Run()
	calls, _ := os.ReadFile(log)
	return string(calls), err
}

func TestBackupUploadsOnlyToThePrivateBucket(t *testing.T) {
	calls, err := runBackup(t, "private-files")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(calls, "s3://private-files/postgres-backups/") || !strings.Contains(calls, "AWS_ACCESS_KEY_ID=private-key") {
		t.Fatalf("backup did not go to the private bucket:\n%s", calls)
	}
	if strings.Contains(calls, "public-") {
		t.Fatalf("backup touched the public bucket or key:\n%s", calls)
	}
}

func TestBackupRefusesAMissingOrPublicBucket(t *testing.T) {
	for _, bucket := range []string{"", "public-images"} {
		calls, err := runBackup(t, bucket)
		if err == nil || strings.Contains(calls, "s3 cp") {
			t.Fatalf("bucket %q must be refused:\n%s", bucket, calls)
		}
	}
}
