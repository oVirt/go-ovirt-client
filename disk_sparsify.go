package ovirtclient

import (
	"fmt"
)

func (o *oVirtClient) SparsifyDisk(diskID DiskID, retries ...RetryStrategy) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if diskID == "" {
		return newError(EBadArgument, "disk ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("sparsifying disk %s", diskID),
		o.logger,
		retries,
		func() error {
			_, err := o.conn.SystemService().DisksService().DiskService(string(diskID)).Sparsify().Send()
			return err
		},
	)
}

func (m *mockClient) SparsifyDisk(diskID DiskID, _ ...RetryStrategy) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if diskID == "" {
		return newError(EBadArgument, "disk ID cannot be empty")
	}
	d, ok := m.disks[diskID]
	if !ok {
		return newError(ENotFound, "disk with ID %s not found", diskID)
	}
	if d.Status() != DiskStatusOK {
		return newError(EUnexpectedDiskStatus, "disk status is %s, not %s", d.Status(), DiskStatusOK)
	}
	return nil
}
