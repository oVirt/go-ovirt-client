package ovirtclient

import (
	"fmt"
	"time"

	ovirtsdk "github.com/ovirt/go-ovirt/v4"
)

// SnapshotID is the identifier of a VM snapshot.
type SnapshotID string

// SnapshotStatus represents the status of a VM snapshot.
type SnapshotStatus string

const (
	// SnapshotStatusOK indicates the snapshot is ready.
	SnapshotStatusOK SnapshotStatus = "ok"
	// SnapshotStatusLocked indicates the snapshot is locked while an operation is in progress.
	SnapshotStatusLocked SnapshotStatus = "locked"
	// SnapshotStatusInPreview indicates the snapshot is currently being previewed.
	SnapshotStatusInPreview SnapshotStatus = "in_preview"
)

// SnapshotType represents the type of a VM snapshot.
type SnapshotType string

const (
	// SnapshotTypeRegular is a regular user-created snapshot.
	SnapshotTypeRegular SnapshotType = "regular"
	// SnapshotTypeActive is the active VM snapshot.
	SnapshotTypeActive SnapshotType = "active"
	// SnapshotTypeStateless is a stateless snapshot.
	SnapshotTypeStateless SnapshotType = "stateless"
	// SnapshotTypePreview is a preview snapshot.
	SnapshotTypePreview SnapshotType = "preview"
)

// SnapshotClient defines the methods for managing VM snapshots.
type SnapshotClient interface {
	// CreateSnapshot creates a new snapshot for the specified VM.
	CreateSnapshot(vmID VMID, description string, params OptionalSnapshotParameters, retries ...RetryStrategy) (Snapshot, error)
	// GetSnapshot retrieves a single snapshot for the specified VM.
	GetSnapshot(vmID VMID, snapshotID SnapshotID, retries ...RetryStrategy) (Snapshot, error)
	// ListSnapshots lists all snapshots for the specified VM.
	ListSnapshots(vmID VMID, retries ...RetryStrategy) ([]Snapshot, error)
	// RemoveSnapshot removes the specified snapshot from the VM.
	RemoveSnapshot(vmID VMID, snapshotID SnapshotID, retries ...RetryStrategy) error
	// RestoreSnapshot restores the specified snapshot on the VM.
	RestoreSnapshot(vmID VMID, snapshotID SnapshotID, params OptionalSnapshotRestoreParameters, retries ...RetryStrategy) error
	// WaitForSnapshotOK waits until the snapshot reaches SnapshotStatusOK.
	WaitForSnapshotOK(vmID VMID, snapshotID SnapshotID, retries ...RetryStrategy) (Snapshot, error)
}

// OptionalSnapshotParameters defines optional parameters for snapshot creation.
type OptionalSnapshotParameters interface {
	// PersistMemoryState returns whether memory state should be persisted in the snapshot.
	PersistMemoryState() *bool
}

// BuildableSnapshotParameters is a buildable version of OptionalSnapshotParameters.
type BuildableSnapshotParameters interface {
	OptionalSnapshotParameters
	// WithPersistMemoryState sets whether to persist memory state in the snapshot.
	WithPersistMemoryState(persist bool) BuildableSnapshotParameters
}

// CreateSnapshotParams creates a buildable set of optional parameters for snapshot creation.
func CreateSnapshotParams() BuildableSnapshotParameters {
	return &snapshotParams{}
}

type snapshotParams struct {
	persistMemoryState *bool
}

func (s *snapshotParams) PersistMemoryState() *bool {
	return s.persistMemoryState
}

func (s *snapshotParams) WithPersistMemoryState(persist bool) BuildableSnapshotParameters {
	s.persistMemoryState = &persist
	return s
}

// OptionalSnapshotRestoreParameters defines optional parameters for restoring a snapshot.
type OptionalSnapshotRestoreParameters interface {
	// RestoreMemory returns whether memory state should be restored.
	RestoreMemory() *bool
}

// BuildableSnapshotRestoreParameters is a buildable version of OptionalSnapshotRestoreParameters.
type BuildableSnapshotRestoreParameters interface {
	OptionalSnapshotRestoreParameters
	// WithRestoreMemory sets whether to restore memory state.
	WithRestoreMemory(restoreMemory bool) BuildableSnapshotRestoreParameters
}

// RestoreSnapshotParams creates a buildable set of optional parameters for restoring a snapshot.
func RestoreSnapshotParams() BuildableSnapshotRestoreParameters {
	return &snapshotRestoreParams{}
}

type snapshotRestoreParams struct {
	restoreMemory *bool
}

func (s *snapshotRestoreParams) RestoreMemory() *bool {
	return s.restoreMemory
}

func (s *snapshotRestoreParams) WithRestoreMemory(restoreMemory bool) BuildableSnapshotRestoreParameters {
	s.restoreMemory = &restoreMemory
	return s
}

// SnapshotData provides read-only access to VM snapshot fields.
type SnapshotData interface {
	// ID returns the identifier of the snapshot.
	ID() SnapshotID
	// VMID returns the identifier of the VM this snapshot belongs to.
	VMID() VMID
	// Description returns the description of the snapshot.
	Description() string
	// SnapshotStatus returns the status of the snapshot.
	SnapshotStatus() SnapshotStatus
	// SnapshotType returns the type of the snapshot.
	SnapshotType() SnapshotType
	// PersistMemoryState returns whether memory state was persisted.
	PersistMemoryState() bool
	// Date returns the creation timestamp of the snapshot.
	Date() time.Time
}

// Snapshot represents a VM snapshot with associated client actions.
type Snapshot interface {
	SnapshotData

	// Remove removes this snapshot from the VM.
	Remove(retries ...RetryStrategy) error
	// Restore restores this snapshot on the VM.
	Restore(params OptionalSnapshotRestoreParameters, retries ...RetryStrategy) error
	// WaitForOK waits until this snapshot reaches SnapshotStatusOK.
	WaitForOK(retries ...RetryStrategy) (Snapshot, error)
}

type snapshot struct {
	client Client

	id                 SnapshotID
	vmID               VMID
	description        string
	status             SnapshotStatus
	snapshotType       SnapshotType
	persistMemoryState bool
	date               time.Time
}

func (s *snapshot) ID() SnapshotID                 { return s.id }
func (s *snapshot) VMID() VMID                     { return s.vmID }
func (s *snapshot) Description() string            { return s.description }
func (s *snapshot) SnapshotStatus() SnapshotStatus { return s.status }
func (s *snapshot) SnapshotType() SnapshotType     { return s.snapshotType }
func (s *snapshot) PersistMemoryState() bool       { return s.persistMemoryState }
func (s *snapshot) Date() time.Time                { return s.date }

func (s *snapshot) Remove(retries ...RetryStrategy) error {
	return s.client.RemoveSnapshot(s.vmID, s.id, retries...)
}

func (s *snapshot) Restore(params OptionalSnapshotRestoreParameters, retries ...RetryStrategy) error {
	return s.client.RestoreSnapshot(s.vmID, s.id, params, retries...)
}

func (s *snapshot) WaitForOK(retries ...RetryStrategy) (Snapshot, error) {
	return s.client.WaitForSnapshotOK(s.vmID, s.id, retries...)
}

func convertSDKSnapshot(sdkObject *ovirtsdk.Snapshot, vmID VMID, client Client) (Snapshot, error) {
	id, ok := sdkObject.Id()
	if !ok {
		return nil, newFieldNotFound("Snapshot", "ID")
	}
	description, _ := sdkObject.Description()
	status, _ := sdkObject.SnapshotStatus()
	snapshotType, _ := sdkObject.SnapshotType()
	persistMemory, _ := sdkObject.PersistMemorystate()
	date, _ := sdkObject.Date()
	if vmObj, ok := sdkObject.Vm(); ok {
		if idFromSDK, ok := vmObj.Id(); ok && idFromSDK != "" {
			vmID = VMID(idFromSDK)
		}
	}

	return &snapshot{
		client:             client,
		id:                 SnapshotID(id),
		vmID:               vmID,
		description:        description,
		status:             SnapshotStatus(status),
		snapshotType:       SnapshotType(snapshotType),
		persistMemoryState: persistMemory,
		date:               date,
	}, nil
}

func (o *oVirtClient) CreateSnapshot(
	vmID VMID,
	description string,
	params OptionalSnapshotParameters,
	retries ...RetryStrategy,
) (result Snapshot, err error) {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if vmID == "" {
		return nil, newError(EBadArgument, "VM ID cannot be empty for snapshot creation")
	}
	if description == "" {
		return nil, newError(EBadArgument, "description cannot be empty for snapshot creation")
	}

	err = retry(
		fmt.Sprintf("creating snapshot %q on VM %s", description, vmID),
		o.logger,
		retries,
		func() error {
			builder := ovirtsdk.NewSnapshotBuilder().Description(description)
			if params != nil && params.PersistMemoryState() != nil {
				builder.PersistMemorystate(*params.PersistMemoryState())
			}
			snap, err := builder.Build()
			if err != nil {
				return wrap(err, EUnidentified, "failed to build snapshot")
			}
			resp, err := o.conn.SystemService().VmsService().VmService(string(vmID)).SnapshotsService().Add().Snapshot(snap).Send()
			if err != nil {
				return err
			}
			sdkSnap, ok := resp.Snapshot()
			if !ok {
				return newFieldNotFound("response from snapshot creation", "snapshot")
			}
			result, err = convertSDKSnapshot(sdkSnap, vmID, o)
			return err
		},
	)
	return result, err
}

func (o *oVirtClient) getSnapshot(vmID VMID, snapshotID SnapshotID) (Snapshot, error) {
	if vmID == "" {
		return nil, newError(EBadArgument, "VM ID cannot be empty")
	}
	if snapshotID == "" {
		return nil, newError(EBadArgument, "snapshot ID cannot be empty")
	}

	resp, err := o.conn.SystemService().VmsService().VmService(string(vmID)).SnapshotsService().SnapshotService(string(snapshotID)).Get().Send()
	if err != nil {
		return nil, err
	}
	sdkSnap, ok := resp.Snapshot()
	if !ok {
		return nil, newFieldNotFound("response from snapshot get", "snapshot")
	}
	return convertSDKSnapshot(sdkSnap, vmID, o)
}

func (o *oVirtClient) GetSnapshot(vmID VMID, snapshotID SnapshotID, retries ...RetryStrategy) (result Snapshot, err error) {
	retries = defaultRetries(retries, defaultReadTimeouts(o))
	if vmID == "" {
		return nil, newError(EBadArgument, "VM ID cannot be empty")
	}
	if snapshotID == "" {
		return nil, newError(EBadArgument, "snapshot ID cannot be empty")
	}

	err = retry(
		fmt.Sprintf("getting snapshot %s on VM %s", snapshotID, vmID),
		o.logger,
		retries,
		func() error {
			result, err = o.getSnapshot(vmID, snapshotID)
			return err
		},
	)
	return result, err
}

func (o *oVirtClient) ListSnapshots(vmID VMID, retries ...RetryStrategy) (result []Snapshot, err error) {
	retries = defaultRetries(retries, defaultReadTimeouts(o))
	if vmID == "" {
		return nil, newError(EBadArgument, "VM ID cannot be empty")
	}

	err = retry(
		fmt.Sprintf("listing snapshots on VM %s", vmID),
		o.logger,
		retries,
		func() error {
			resp, err := o.conn.SystemService().VmsService().VmService(string(vmID)).SnapshotsService().List().Send()
			if err != nil {
				return err
			}
			sdkSlice, ok := resp.Snapshots()
			if !ok {
				result = []Snapshot{}
				return nil
			}
			items := sdkSlice.Slice()
			result = make([]Snapshot, len(items))
			for i, item := range items {
				result[i], err = convertSDKSnapshot(item, vmID, o)
				if err != nil {
					return err
				}
			}
			return nil
		},
	)
	return result, err
}

func (o *oVirtClient) RemoveSnapshot(vmID VMID, snapshotID SnapshotID, retries ...RetryStrategy) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if vmID == "" {
		return newError(EBadArgument, "VM ID cannot be empty")
	}
	if snapshotID == "" {
		return newError(EBadArgument, "snapshot ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("removing snapshot %s on VM %s", snapshotID, vmID),
		o.logger,
		retries,
		func() error {
			_, err := o.conn.SystemService().VmsService().VmService(string(vmID)).SnapshotsService().SnapshotService(string(snapshotID)).Remove().Send()
			return err
		},
	)
}

func (o *oVirtClient) RestoreSnapshot(
	vmID VMID,
	snapshotID SnapshotID,
	params OptionalSnapshotRestoreParameters,
	retries ...RetryStrategy,
) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if vmID == "" {
		return newError(EBadArgument, "VM ID cannot be empty")
	}
	if snapshotID == "" {
		return newError(EBadArgument, "snapshot ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("restoring snapshot %s on VM %s", snapshotID, vmID),
		o.logger,
		retries,
		func() error {
			req := o.conn.SystemService().VmsService().VmService(string(vmID)).SnapshotsService().SnapshotService(string(snapshotID)).Restore()
			if params != nil && params.RestoreMemory() != nil {
				req.RestoreMemory(*params.RestoreMemory())
			}
			_, err := req.Send()
			return err
		},
	)
}

func (o *oVirtClient) WaitForSnapshotOK(vmID VMID, snapshotID SnapshotID, retries ...RetryStrategy) (result Snapshot, err error) {
	retries = defaultRetries(retries, defaultLongTimeouts(o))
	err = retry(
		fmt.Sprintf("waiting for snapshot %s on VM %s to become OK", snapshotID, vmID),
		o.logger,
		retries,
		func() error {
			snap, err := o.getSnapshot(vmID, snapshotID)
			if err != nil {
				return err
			}
			switch snap.SnapshotStatus() {
			case SnapshotStatusOK:
				result = snap
				return nil
			case SnapshotStatusLocked:
				return newError(EPending, "snapshot status is %s, not %s", snap.SnapshotStatus(), SnapshotStatusOK)
			default:
				return newError(EUnexpectedSnapshotStatus, "snapshot status is %s, not %s", snap.SnapshotStatus(), SnapshotStatusOK)
			}
		},
	)
	return result, err
}

func (m *mockClient) CreateSnapshot(
	vmID VMID,
	description string,
	params OptionalSnapshotParameters,
	_ ...RetryStrategy,
) (Snapshot, error) {
	m.lock.Lock()
	defer m.lock.Unlock()

	if vmID == "" {
		return nil, newError(EBadArgument, "VM ID cannot be empty for snapshot creation")
	}
	if description == "" {
		return nil, newError(EBadArgument, "description cannot be empty for snapshot creation")
	}
	if _, ok := m.vms[vmID]; !ok {
		return nil, newError(ENotFound, "VM with ID %s not found", vmID)
	}

	persistMemory := true
	if params != nil && params.PersistMemoryState() != nil {
		persistMemory = *params.PersistMemoryState()
	}

	id := SnapshotID(m.GenerateUUID())
	snap := &snapshot{
		client:             m,
		id:                 id,
		vmID:               vmID,
		description:        description,
		status:             SnapshotStatusOK,
		snapshotType:       SnapshotTypeRegular,
		persistMemoryState: persistMemory,
		date:               time.Now().UTC(),
	}
	if m.snapshotsByVM[vmID] == nil {
		m.snapshotsByVM[vmID] = map[SnapshotID]*snapshot{}
	}
	m.snapshotsByVM[vmID][id] = snap
	return snap, nil
}

func (m *mockClient) GetSnapshot(vmID VMID, snapshotID SnapshotID, _ ...RetryStrategy) (Snapshot, error) {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.vms[vmID]; !ok {
		return nil, newError(ENotFound, "VM with ID %s not found", vmID)
	}
	snap, ok := m.snapshotsByVM[vmID][snapshotID]
	if !ok {
		return nil, newError(ENotFound, "snapshot with ID %s not found on VM %s", snapshotID, vmID)
	}
	return snap, nil
}

func (m *mockClient) ListSnapshots(vmID VMID, _ ...RetryStrategy) ([]Snapshot, error) {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.vms[vmID]; !ok {
		return nil, newError(ENotFound, "VM with ID %s not found", vmID)
	}
	snaps := m.snapshotsByVM[vmID]
	result := make([]Snapshot, 0, len(snaps))
	for _, s := range snaps {
		result = append(result, s)
	}
	return result, nil
}

func (m *mockClient) RemoveSnapshot(vmID VMID, snapshotID SnapshotID, _ ...RetryStrategy) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.vms[vmID]; !ok {
		return newError(ENotFound, "VM with ID %s not found", vmID)
	}
	if _, ok := m.snapshotsByVM[vmID][snapshotID]; !ok {
		return newError(ENotFound, "snapshot with ID %s not found on VM %s", snapshotID, vmID)
	}
	delete(m.snapshotsByVM[vmID], snapshotID)
	return nil
}

func (m *mockClient) RestoreSnapshot(
	vmID VMID,
	snapshotID SnapshotID,
	_ OptionalSnapshotRestoreParameters,
	_ ...RetryStrategy,
) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.vms[vmID]; !ok {
		return newError(ENotFound, "VM with ID %s not found", vmID)
	}
	if _, ok := m.snapshotsByVM[vmID][snapshotID]; !ok {
		return newError(ENotFound, "snapshot with ID %s not found on VM %s", snapshotID, vmID)
	}
	return nil
}

func (m *mockClient) WaitForSnapshotOK(vmID VMID, snapshotID SnapshotID, _ ...RetryStrategy) (Snapshot, error) {
	return m.GetSnapshot(vmID, snapshotID)
}
