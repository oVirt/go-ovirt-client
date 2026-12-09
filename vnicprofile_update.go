package ovirtclient

import (
	"fmt"

	ovirtsdk "github.com/ovirt/go-ovirt/v4"
)

// UpdateVNICProfileParameters defines optional parameters for updating a VNIC profile.
type UpdateVNICProfileParameters interface {
	// Name returns the new name for the VNIC profile, or nil to leave unchanged.
	Name() *string
	// Description returns the new description for the VNIC profile, or nil to leave unchanged.
	Description() *string
	// PortMirroring returns the new port mirroring setting, or nil to leave unchanged.
	PortMirroring() *bool
}

// BuildableUpdateVNICProfileParameters is a buildable version of UpdateVNICProfileParameters.
type BuildableUpdateVNICProfileParameters interface {
	UpdateVNICProfileParameters
	// WithName sets the new name for the VNIC profile.
	WithName(name string) BuildableUpdateVNICProfileParameters
	// WithDescription sets the new description for the VNIC profile.
	WithDescription(description string) BuildableUpdateVNICProfileParameters
	// WithPortMirroring sets port mirroring on the VNIC profile.
	WithPortMirroring(enabled bool) BuildableUpdateVNICProfileParameters
}

// UpdateVNICProfileParams creates a buildable set of parameters for updating a VNIC profile.
func UpdateVNICProfileParams() BuildableUpdateVNICProfileParameters {
	return &updateVNICProfileParams{}
}

type updateVNICProfileParams struct {
	name          *string
	description   *string
	portMirroring *bool
}

func (u *updateVNICProfileParams) Name() *string        { return u.name }
func (u *updateVNICProfileParams) Description() *string { return u.description }
func (u *updateVNICProfileParams) PortMirroring() *bool { return u.portMirroring }

func (u *updateVNICProfileParams) WithName(name string) BuildableUpdateVNICProfileParameters {
	u.name = &name
	return u
}

func (u *updateVNICProfileParams) WithDescription(description string) BuildableUpdateVNICProfileParameters {
	u.description = &description
	return u
}

func (u *updateVNICProfileParams) WithPortMirroring(enabled bool) BuildableUpdateVNICProfileParameters {
	u.portMirroring = &enabled
	return u
}

func (o *oVirtClient) UpdateVNICProfile(
	id VNICProfileID,
	params UpdateVNICProfileParameters,
	retries ...RetryStrategy,
) (result VNICProfile, err error) {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if id == "" {
		return nil, newError(EBadArgument, "VNIC profile ID cannot be empty")
	}

	err = retry(
		fmt.Sprintf("updating VNIC profile %s", id),
		o.logger,
		retries,
		func() error {
			builder := ovirtsdk.NewVnicProfileBuilder()
			if params != nil {
				if params.Name() != nil {
					if *params.Name() == "" {
						return newError(EBadArgument, "VNIC profile name cannot be empty")
					}
					builder.Name(*params.Name())
				}
				if params.Description() != nil {
					builder.Description(*params.Description())
				}
				if params.PortMirroring() != nil {
					builder.PortMirroring(*params.PortMirroring())
				}
			}
			profile, err := builder.Build()
			if err != nil {
				return wrap(err, EUnidentified, "failed to build VNIC profile")
			}
			resp, err := o.conn.SystemService().VnicProfilesService().ProfileService(string(id)).Update().Profile(profile).Send()
			if err != nil {
				return err
			}
			updated, ok := resp.Profile()
			if !ok {
				return newFieldNotFound("response from VNIC profile update", "profile")
			}
			result, err = convertSDKVNICProfile(updated, o)
			return err
		},
	)
	return result, err
}

func (m *mockClient) UpdateVNICProfile(
	id VNICProfileID,
	params UpdateVNICProfileParameters,
	_ ...RetryStrategy,
) (VNICProfile, error) {
	m.lock.Lock()
	defer m.lock.Unlock()

	if id == "" {
		return nil, newError(EBadArgument, "VNIC profile ID cannot be empty")
	}
	existing, ok := m.vnicProfiles[id]
	if !ok {
		return nil, newError(ENotFound, "VNIC profile with ID %s not found", id)
	}
	if params != nil && params.Name() != nil {
		if *params.Name() == "" {
			return nil, newError(EBadArgument, "VNIC profile name cannot be empty")
		}
		for otherID, other := range m.vnicProfiles {
			if otherID != id && other.name == *params.Name() {
				return nil, newError(EConflict, "VNIC profile name is already in use")
			}
		}
		existing.name = *params.Name()
	}
	return existing, nil
}
