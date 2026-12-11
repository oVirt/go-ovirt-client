package ovirtclient

import (
	"errors"
	"testing"
)

func TestFindTestStorageDomainIDSkipsDownDatacenter(t *testing.T) {
	t.Parallel()

	client := NewMock().(*mockClient)
	client.lock.Lock()

	var upDCID DatacenterID
	for id := range client.dataCenters {
		upDCID = id
		break
	}
	downDCID := DatacenterID("down-dc-id")
	client.dataCenters[downDCID] = &datacenterWithClusters{
		datacenter: datacenter{
			id:     downDCID,
			name:   "down-dc",
			status: DatacenterStatusMaintenance,
		},
	}

	downSD := generateTestStorageDomain(downDCID)
	downSD.id = StorageDomainID("down-sd-id")

	// Replace existing storage domains with only the down-DC domain first to verify error when none are in an up DC.
	origSDs := client.storageDomains
	client.storageDomains = map[StorageDomainID]*storageDomain{
		downSD.id: downSD,
	}
	client.lock.Unlock()

	if _, err := findTestStorageDomainID("", client); !errors.Is(err, errNoTestStorageDomainFound) {
		t.Fatalf("expected errNoTestStorageDomainFound when only down-DC storage domain exists, got %v", err)
	}
	if err := verifyTestStorageDomainID(client, downSD.id); err == nil {
		t.Fatalf("expected verifyTestStorageDomainID to fail for storage domain in down datacenter")
	}

	// Add an up-DC storage domain and verify it is selected.
	upSD := generateTestStorageDomain(upDCID)
	upSD.id = StorageDomainID("up-sd-id")
	client.lock.Lock()
	client.storageDomains = origSDs
	client.storageDomains[downSD.id] = downSD
	client.storageDomains[upSD.id] = upSD
	client.lock.Unlock()

	selected, err := findTestStorageDomainID("", client)
	if err != nil {
		t.Fatalf("unexpected error selecting test storage domain: %v", err)
	}
	if selected == downSD.id {
		t.Fatalf("selected storage domain %s in down datacenter instead of up datacenter", selected)
	}
	if err := verifyTestStorageDomainID(client, upSD.id); err != nil {
		t.Fatalf("expected verifyTestStorageDomainID to succeed for up-DC storage domain, got %v", err)
	}
}
