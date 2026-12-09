package ovirtclient_test

import "testing"

func TestStorageDomainAttachLifecycle(t *testing.T) {
	t.Parallel()
	helper := getHelper(t)
	client := helper.GetClient()

	dcs, err := client.ListDatacenters()
	if err != nil || len(dcs) == 0 {
		t.Fatalf("failed to list datacenters: %v", err)
	}
	dcID := dcs[0].ID()
	sdID := helper.GetStorageDomainID()

	if err := client.AttachStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to attach storage domain: %v", err)
	}
	if err := client.DeactivateStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to deactivate storage domain: %v", err)
	}
	if err := client.ActivateStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to activate storage domain: %v", err)
	}
	if err := client.DetachStorageDomain(dcID, sdID); err != nil {
		t.Fatalf("failed to detach storage domain: %v", err)
	}
}
