package ovirtclient

import (
	"fmt"

	ovirtsdk "github.com/ovirt/go-ovirt/v4"
)

// UserID is the identifier of an oVirt user.
type UserID string

// RoleID is the identifier of an oVirt role.
type RoleID string

// PermissionID is the identifier of an oVirt permission.
type PermissionID string

// PermissionClient defines methods for listing users/roles and managing VM permissions.
type PermissionClient interface {
	// ListUsers returns all users in the oVirt engine.
	ListUsers(retries ...RetryStrategy) ([]User, error)
	// ListRoles returns all roles in the oVirt engine.
	ListRoles(retries ...RetryStrategy) ([]Role, error)
	// ListVMPermissions lists all permissions assigned to the specified VM.
	ListVMPermissions(vmID VMID, retries ...RetryStrategy) ([]Permission, error)
	// AddVMPermission assigns a role to a user on the specified VM.
	AddVMPermission(vmID VMID, userID UserID, roleID RoleID, retries ...RetryStrategy) (Permission, error)
	// RemoveVMPermission removes a permission from the specified VM.
	RemoveVMPermission(vmID VMID, permissionID PermissionID, retries ...RetryStrategy) error
}

// UserData provides read-only access to User fields.
type UserData interface {
	// ID returns the user identifier.
	ID() UserID
	// UserName returns the user's username.
	UserName() string
}

// User represents an oVirt user.
type User interface {
	UserData
}

type user struct {
	id       UserID
	userName string
}

func (u *user) ID() UserID       { return u.id }
func (u *user) UserName() string { return u.userName }

// RoleData provides read-only access to Role fields.
type RoleData interface {
	// ID returns the role identifier.
	ID() RoleID
	// Name returns the role name.
	Name() string
}

// Role represents an oVirt role.
type Role interface {
	RoleData
}

type role struct {
	id   RoleID
	name string
}

func (r *role) ID() RoleID   { return r.id }
func (r *role) Name() string { return r.name }

// PermissionData provides read-only access to Permission fields.
type PermissionData interface {
	// ID returns the permission identifier.
	ID() PermissionID
	// RoleID returns the assigned role identifier.
	RoleID() RoleID
	// UserID returns the assigned user identifier, if any.
	UserID() UserID
	// VMID returns the VM identifier this permission applies to.
	VMID() VMID
}

// Permission represents an oVirt permission assignment.
type Permission interface {
	PermissionData
	// Remove removes this permission from its VM.
	Remove(retries ...RetryStrategy) error
}

type permission struct {
	client Client
	id     PermissionID
	roleID RoleID
	userID UserID
	vmID   VMID
}

func (p *permission) ID() PermissionID { return p.id }
func (p *permission) RoleID() RoleID   { return p.roleID }
func (p *permission) UserID() UserID   { return p.userID }
func (p *permission) VMID() VMID       { return p.vmID }

func (p *permission) Remove(retries ...RetryStrategy) error {
	return p.client.RemoveVMPermission(p.vmID, p.id, retries...)
}

func convertSDKUser(sdkObject *ovirtsdk.User) (User, error) {
	id, ok := sdkObject.Id()
	if !ok {
		return nil, newFieldNotFound("User", "ID")
	}
	userName, _ := sdkObject.UserName()
	return &user{id: UserID(id), userName: userName}, nil
}

func convertSDKRole(sdkObject *ovirtsdk.Role) (Role, error) {
	id, ok := sdkObject.Id()
	if !ok {
		return nil, newFieldNotFound("Role", "ID")
	}
	name, _ := sdkObject.Name()
	return &role{id: RoleID(id), name: name}, nil
}

func convertSDKPermission(sdkObject *ovirtsdk.Permission, vmID VMID, client Client) (Permission, error) {
	id, ok := sdkObject.Id()
	if !ok {
		return nil, newFieldNotFound("Permission", "ID")
	}
	var roleID RoleID
	if r, ok := sdkObject.Role(); ok {
		if rID, ok := r.Id(); ok {
			roleID = RoleID(rID)
		}
	}
	var userID UserID
	if u, ok := sdkObject.User(); ok {
		if uID, ok := u.Id(); ok {
			userID = UserID(uID)
		}
	}
	if v, ok := sdkObject.Vm(); ok {
		if vID, ok := v.Id(); ok && vID != "" {
			vmID = VMID(vID)
		}
	}
	return &permission{
		client: client,
		id:     PermissionID(id),
		roleID: roleID,
		userID: userID,
		vmID:   vmID,
	}, nil
}

func (o *oVirtClient) ListUsers(retries ...RetryStrategy) (result []User, err error) {
	retries = defaultRetries(retries, defaultReadTimeouts(o))
	err = retry(
		"listing users",
		o.logger,
		retries,
		func() error {
			resp, err := o.conn.SystemService().UsersService().List().Send()
			if err != nil {
				return err
			}
			slice, ok := resp.Users()
			if !ok {
				result = []User{}
				return nil
			}
			items := slice.Slice()
			result = make([]User, len(items))
			for i, item := range items {
				result[i], err = convertSDKUser(item)
				if err != nil {
					return err
				}
			}
			return nil
		},
	)
	return result, err
}

func (o *oVirtClient) ListRoles(retries ...RetryStrategy) (result []Role, err error) {
	retries = defaultRetries(retries, defaultReadTimeouts(o))
	err = retry(
		"listing roles",
		o.logger,
		retries,
		func() error {
			resp, err := o.conn.SystemService().RolesService().List().Send()
			if err != nil {
				return err
			}
			slice, ok := resp.Roles()
			if !ok {
				result = []Role{}
				return nil
			}
			items := slice.Slice()
			result = make([]Role, len(items))
			for i, item := range items {
				result[i], err = convertSDKRole(item)
				if err != nil {
					return err
				}
			}
			return nil
		},
	)
	return result, err
}

func (o *oVirtClient) ListVMPermissions(vmID VMID, retries ...RetryStrategy) (result []Permission, err error) {
	retries = defaultRetries(retries, defaultReadTimeouts(o))
	if vmID == "" {
		return nil, newError(EBadArgument, "VM ID cannot be empty")
	}
	err = retry(
		fmt.Sprintf("listing permissions for VM %s", vmID),
		o.logger,
		retries,
		func() error {
			resp, err := o.conn.SystemService().VmsService().VmService(string(vmID)).PermissionsService().List().Send()
			if err != nil {
				return err
			}
			slice, ok := resp.Permissions()
			if !ok {
				result = []Permission{}
				return nil
			}
			items := slice.Slice()
			result = make([]Permission, len(items))
			for i, item := range items {
				result[i], err = convertSDKPermission(item, vmID, o)
				if err != nil {
					return err
				}
			}
			return nil
		},
	)
	return result, err
}

func (o *oVirtClient) AddVMPermission(
	vmID VMID,
	userID UserID,
	roleID RoleID,
	retries ...RetryStrategy,
) (result Permission, err error) {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if vmID == "" {
		return nil, newError(EBadArgument, "VM ID cannot be empty")
	}
	if userID == "" {
		return nil, newError(EBadArgument, "user ID cannot be empty")
	}
	if roleID == "" {
		return nil, newError(EBadArgument, "role ID cannot be empty")
	}

	err = retry(
		fmt.Sprintf("adding permission (user=%s, role=%s) to VM %s", userID, roleID, vmID),
		o.logger,
		retries,
		func() error {
			perm, err := ovirtsdk.NewPermissionBuilder().
				UserBuilder(ovirtsdk.NewUserBuilder().Id(string(userID))).
				RoleBuilder(ovirtsdk.NewRoleBuilder().Id(string(roleID))).
				Build()
			if err != nil {
				return wrap(err, EUnidentified, "failed to build permission")
			}
			resp, err := o.conn.SystemService().VmsService().VmService(string(vmID)).PermissionsService().Add().Permission(perm).Send()
			if err != nil {
				return err
			}
			sdkPerm, ok := resp.Permission()
			if !ok {
				return newFieldNotFound("response from permission creation", "permission")
			}
			result, err = convertSDKPermission(sdkPerm, vmID, o)
			return err
		},
	)
	return result, err
}

func (o *oVirtClient) RemoveVMPermission(vmID VMID, permissionID PermissionID, retries ...RetryStrategy) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if vmID == "" {
		return newError(EBadArgument, "VM ID cannot be empty")
	}
	if permissionID == "" {
		return newError(EBadArgument, "permission ID cannot be empty")
	}
	return retry(
		fmt.Sprintf("removing permission %s from VM %s", permissionID, vmID),
		o.logger,
		retries,
		func() error {
			_, err := o.conn.SystemService().VmsService().VmService(string(vmID)).PermissionsService().PermissionService(string(permissionID)).Remove().Send()
			return err
		},
	)
}

func (m *mockClient) ListUsers(_ ...RetryStrategy) ([]User, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	result := make([]User, 0, len(m.users))
	for _, u := range m.users {
		result = append(result, u)
	}
	return result, nil
}

func (m *mockClient) ListRoles(_ ...RetryStrategy) ([]Role, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	result := make([]Role, 0, len(m.roles))
	for _, r := range m.roles {
		result = append(result, r)
	}
	return result, nil
}

func (m *mockClient) ListVMPermissions(vmID VMID, _ ...RetryStrategy) ([]Permission, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	if _, ok := m.vms[vmID]; !ok {
		return nil, newError(ENotFound, "VM with ID %s not found", vmID)
	}
	perms := m.vmPermissions[vmID]
	result := make([]Permission, 0, len(perms))
	for _, p := range perms {
		result = append(result, p)
	}
	return result, nil
}

func (m *mockClient) AddVMPermission(vmID VMID, userID UserID, roleID RoleID, _ ...RetryStrategy) (Permission, error) {
	m.lock.Lock()
	defer m.lock.Unlock()
	if _, ok := m.vms[vmID]; !ok {
		return nil, newError(ENotFound, "VM with ID %s not found", vmID)
	}
	if _, ok := m.users[userID]; !ok {
		return nil, newError(ENotFound, "user with ID %s not found", userID)
	}
	if _, ok := m.roles[roleID]; !ok {
		return nil, newError(ENotFound, "role with ID %s not found", roleID)
	}
	id := PermissionID(m.GenerateUUID())
	perm := &permission{
		client: m,
		id:     id,
		roleID: roleID,
		userID: userID,
		vmID:   vmID,
	}
	if m.vmPermissions[vmID] == nil {
		m.vmPermissions[vmID] = map[PermissionID]*permission{}
	}
	m.vmPermissions[vmID][id] = perm
	return perm, nil
}

func (m *mockClient) RemoveVMPermission(vmID VMID, permissionID PermissionID, _ ...RetryStrategy) error {
	m.lock.Lock()
	defer m.lock.Unlock()
	if _, ok := m.vms[vmID]; !ok {
		return newError(ENotFound, "VM with ID %s not found", vmID)
	}
	if _, ok := m.vmPermissions[vmID][permissionID]; !ok {
		return newError(ENotFound, "permission with ID %s not found on VM %s", permissionID, vmID)
	}
	delete(m.vmPermissions[vmID], permissionID)
	return nil
}
