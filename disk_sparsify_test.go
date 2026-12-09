package ovirtclient_test

import (
	"testing"

	ovirtclient "github.com/ovirt/go-ovirt-client/v3"
)

func TestDiskAdvancedOptionsAndSparsify(t *testing.T) {
	t.Parallel()
	helper := getHelper(t)
	client := helper.GetClient()

	params := ovirtclient.CreateDiskParams().
		MustWithAlias("adv-disk").
		MustWithSparse(true).
		WithWipeAfterDelete(true).
		WithShareable(false).
		WithBackup(ovirtclient.DiskBackupIncremental)

	disk, err := client.CreateDisk(
		helper.GetStorageDomainID(),
		ovirtclient.ImageFormatRaw,
		ovirtclient.MinDiskSizeOVirt,
		params,
	)
	if err != nil {
		t.Fatalf("failed to create disk: %v", err)
	}
	t.Cleanup(func() {
		_ = disk.Remove()
	})

	if !disk.WipeAfterDelete() {
		t.Fatalf("expected WipeAfterDelete to be true")
	}
	if disk.Shareable() {
		t.Fatalf("expected Shareable to be false")
	}
	if disk.Backup() != ovirtclient.DiskBackupIncremental {
		t.Fatalf("expected Backup %q, got %q", ovirtclient.DiskBackupIncremental, disk.Backup())
	}

	updated, err := disk.Update(
		ovirtclient.UpdateDiskParams().
			WithWipeAfterDelete(false).
			WithShareable(true).
			WithBackup(ovirtclient.DiskBackupNone),
	)
	if err != nil {
		t.Fatalf("failed to update disk: %v", err)
	}
	if updated.WipeAfterDelete() {
		t.Fatalf("expected WipeAfterDelete to be false after update")
	}
	if !updated.Shareable() {
		t.Fatalf("expected Shareable to be true after update")
	}
	if updated.Backup() != ovirtclient.DiskBackupNone {
		t.Fatalf("expected Backup %q after update, got %q", ovirtclient.DiskBackupNone, updated.Backup())
	}

	if err := updated.Sparsify(); err != nil {
		t.Fatalf("failed to sparsify disk: %v", err)
	}
}
