package ovirtclient_test

import (
	"fmt"
	"testing"
)

func TestVMPermissionsLifecycle(t *testing.T) {
	t.Parallel()
	helper := getHelper(t)
	client := helper.GetClient()

	users, err := client.ListUsers()
	if err != nil || len(users) == 0 {
		t.Fatalf("failed to list users: %v", err)
	}
	roles, err := client.ListRoles()
	if err != nil || len(roles) == 0 {
		t.Fatalf("failed to list roles: %v", err)
	}

	vm, err := client.CreateVM(
		helper.GetClusterID(),
		helper.GetBlankTemplateID(),
		fmt.Sprintf("perm-test-%s", helper.GenerateRandomID(5)),
		nil,
	)
	if err != nil {
		t.Fatalf("failed to create test VM: %v", err)
	}
	t.Cleanup(func() {
		_ = vm.Remove()
	})

	perm, err := client.AddVMPermission(vm.ID(), users[0].ID(), roles[0].ID())
	if err != nil {
		t.Fatalf("failed to add VM permission: %v", err)
	}
	if perm.UserID() != users[0].ID() || perm.RoleID() != roles[0].ID() {
		t.Fatalf("unexpected permission fields: user=%s role=%s", perm.UserID(), perm.RoleID())
	}

	perms, err := client.ListVMPermissions(vm.ID())
	if err != nil || len(perms) == 0 {
		t.Fatalf("failed to list VM permissions: %v", err)
	}

	if err := perm.Remove(); err != nil {
		t.Fatalf("failed to remove VM permission: %v", err)
	}
}
