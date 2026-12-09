package ovirtclient_test

import (
	"fmt"
	"testing"

	ovirtclient "github.com/ovirt/go-ovirt-client/v3"
)

func TestVMSnapshotLifecycle(t *testing.T) {
	t.Parallel()
	helper := getHelper(t)
	client := helper.GetClient()

	vm, err := client.CreateVM(
		helper.GetClusterID(),
		helper.GetBlankTemplateID(),
		fmt.Sprintf("snapshot-test-%s", helper.GenerateRandomID(5)),
		nil,
	)
	if err != nil {
		t.Fatalf("failed to create test VM: %v", err)
	}
	t.Cleanup(func() {
		_ = vm.Remove()
	})

	snap, err := client.CreateSnapshot(
		vm.ID(),
		"test-snapshot",
		ovirtclient.CreateSnapshotParams().WithPersistMemoryState(false),
	)
	if err != nil {
		t.Fatalf("failed to create snapshot: %v", err)
	}
	if snap.Description() != "test-snapshot" {
		t.Fatalf("expected snapshot description %q, got %q", "test-snapshot", snap.Description())
	}

	snap, err = snap.WaitForOK()
	if err != nil {
		t.Fatalf("failed waiting for snapshot OK: %v", err)
	}
	if snap.SnapshotStatus() != ovirtclient.SnapshotStatusOK {
		t.Fatalf("expected snapshot status %s, got %s", ovirtclient.SnapshotStatusOK, snap.SnapshotStatus())
	}

	fetched, err := client.GetSnapshot(vm.ID(), snap.ID())
	if err != nil {
		t.Fatalf("failed to get snapshot: %v", err)
	}
	if fetched.ID() != snap.ID() {
		t.Fatalf("expected snapshot ID %s, got %s", snap.ID(), fetched.ID())
	}

	list, err := client.ListSnapshots(vm.ID())
	if err != nil {
		t.Fatalf("failed to list snapshots: %v", err)
	}
	if len(list) == 0 {
		t.Fatalf("expected at least 1 snapshot in list")
	}

	if err := snap.Restore(ovirtclient.RestoreSnapshotParams().WithRestoreMemory(false)); err != nil {
		t.Fatalf("failed to restore snapshot: %v", err)
	}

	if err := snap.Remove(); err != nil {
		t.Fatalf("failed to remove snapshot: %v", err)
	}
}
