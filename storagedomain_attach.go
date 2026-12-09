package ovirtclient

import (
	"fmt"

	ovirtsdk "github.com/ovirt/go-ovirt/v4"
)

func (o *oVirtClient) AttachStorageDomain(
	datacenterID DatacenterID,
	storageDomainID StorageDomainID,
	retries ...RetryStrategy,
) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if datacenterID == "" {
		return newError(EBadArgument, "datacenter ID cannot be empty")
	}
	if storageDomainID == "" {
		return newError(EBadArgument, "storage domain ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("attaching storage domain %s to datacenter %s", storageDomainID, datacenterID),
		o.logger,
		retries,
		func() error {
			sd, err := ovirtsdk.NewStorageDomainBuilder().Id(string(storageDomainID)).Build()
			if err != nil {
				return wrap(err, EUnidentified, "failed to build storage domain reference")
			}
			_, err = o.conn.SystemService().
				DataCentersService().
				DataCenterService(string(datacenterID)).
				StorageDomainsService().
				Add().
				StorageDomain(sd).
				Send()
			return err
		},
	)
}

func (o *oVirtClient) DetachStorageDomain(
	datacenterID DatacenterID,
	storageDomainID StorageDomainID,
	retries ...RetryStrategy,
) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if datacenterID == "" {
		return newError(EBadArgument, "datacenter ID cannot be empty")
	}
	if storageDomainID == "" {
		return newError(EBadArgument, "storage domain ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("detaching storage domain %s from datacenter %s", storageDomainID, datacenterID),
		o.logger,
		retries,
		func() error {
			_, err := o.conn.SystemService().
				DataCentersService().
				DataCenterService(string(datacenterID)).
				StorageDomainsService().
				StorageDomainService(string(storageDomainID)).
				Remove().
				Send()
			return err
		},
	)
}

func (o *oVirtClient) ActivateStorageDomain(
	datacenterID DatacenterID,
	storageDomainID StorageDomainID,
	retries ...RetryStrategy,
) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if datacenterID == "" {
		return newError(EBadArgument, "datacenter ID cannot be empty")
	}
	if storageDomainID == "" {
		return newError(EBadArgument, "storage domain ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("activating storage domain %s in datacenter %s", storageDomainID, datacenterID),
		o.logger,
		retries,
		func() error {
			_, err := o.conn.SystemService().
				DataCentersService().
				DataCenterService(string(datacenterID)).
				StorageDomainsService().
				StorageDomainService(string(storageDomainID)).
				Activate().
				Send()
			return err
		},
	)
}

func (o *oVirtClient) DeactivateStorageDomain(
	datacenterID DatacenterID,
	storageDomainID StorageDomainID,
	retries ...RetryStrategy,
) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if datacenterID == "" {
		return newError(EBadArgument, "datacenter ID cannot be empty")
	}
	if storageDomainID == "" {
		return newError(EBadArgument, "storage domain ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("deactivating storage domain %s in datacenter %s", storageDomainID, datacenterID),
		o.logger,
		retries,
		func() error {
			_, err := o.conn.SystemService().
				DataCentersService().
				DataCenterService(string(datacenterID)).
				StorageDomainsService().
				StorageDomainService(string(storageDomainID)).
				Deactivate().
				Send()
			return err
		},
	)
}

func (m *mockClient) AttachStorageDomain(
	datacenterID DatacenterID,
	storageDomainID StorageDomainID,
	_ ...RetryStrategy,
) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.dataCenters[datacenterID]; !ok {
		return newError(ENotFound, "datacenter with ID %s not found", datacenterID)
	}
	if _, ok := m.storageDomains[storageDomainID]; !ok {
		return newError(ENotFound, "storage domain with ID %s not found", storageDomainID)
	}
	if m.attachedStorageDomains[datacenterID] == nil {
		m.attachedStorageDomains[datacenterID] = map[StorageDomainID]StorageDomainStatus{}
	}
	m.attachedStorageDomains[datacenterID][storageDomainID] = StorageDomainStatusActive
	return nil
}

func (m *mockClient) DetachStorageDomain(
	datacenterID DatacenterID,
	storageDomainID StorageDomainID,
	_ ...RetryStrategy,
) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.dataCenters[datacenterID]; !ok {
		return newError(ENotFound, "datacenter with ID %s not found", datacenterID)
	}
	if _, ok := m.attachedStorageDomains[datacenterID][storageDomainID]; !ok {
		return newError(ENotFound, "storage domain %s is not attached to datacenter %s", storageDomainID, datacenterID)
	}
	delete(m.attachedStorageDomains[datacenterID], storageDomainID)
	return nil
}

func (m *mockClient) ActivateStorageDomain(
	datacenterID DatacenterID,
	storageDomainID StorageDomainID,
	_ ...RetryStrategy,
) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.attachedStorageDomains[datacenterID][storageDomainID]; !ok {
		return newError(ENotFound, "storage domain %s is not attached to datacenter %s", storageDomainID, datacenterID)
	}
	m.attachedStorageDomains[datacenterID][storageDomainID] = StorageDomainStatusActive
	return nil
}

func (m *mockClient) DeactivateStorageDomain(
	datacenterID DatacenterID,
	storageDomainID StorageDomainID,
	_ ...RetryStrategy,
) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.attachedStorageDomains[datacenterID][storageDomainID]; !ok {
		return newError(ENotFound, "storage domain %s is not attached to datacenter %s", storageDomainID, datacenterID)
	}
	m.attachedStorageDomains[datacenterID][storageDomainID] = StorageDomainStatusMaintenance
	return nil
}
