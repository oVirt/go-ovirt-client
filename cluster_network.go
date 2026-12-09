package ovirtclient

import (
	"fmt"

	ovirtsdk "github.com/ovirt/go-ovirt/v4"
)

// ClusterNetworkClient defines methods for managing network attachments on clusters.
type ClusterNetworkClient interface {
	// ListClusterNetworks lists all networks attached to the specified cluster.
	ListClusterNetworks(clusterID ClusterID, retries ...RetryStrategy) ([]Network, error)
	// AddClusterNetwork attaches a network to the specified cluster.
	AddClusterNetwork(clusterID ClusterID, networkID NetworkID, retries ...RetryStrategy) error
	// RemoveClusterNetwork detaches a network from the specified cluster.
	RemoveClusterNetwork(clusterID ClusterID, networkID NetworkID, retries ...RetryStrategy) error
}

func (o *oVirtClient) ListClusterNetworks(clusterID ClusterID, retries ...RetryStrategy) (result []Network, err error) {
	retries = defaultRetries(retries, defaultReadTimeouts(o))
	if clusterID == "" {
		return nil, newError(EBadArgument, "cluster ID cannot be empty")
	}

	err = retry(
		fmt.Sprintf("listing networks for cluster %s", clusterID),
		o.logger,
		retries,
		func() error {
			resp, err := o.conn.SystemService().ClustersService().ClusterService(string(clusterID)).NetworksService().List().Send()
			if err != nil {
				return err
			}
			slice, ok := resp.Networks()
			if !ok {
				result = []Network{}
				return nil
			}
			items := slice.Slice()
			result = make([]Network, len(items))
			for i, item := range items {
				result[i], err = convertSDKNetwork(item, o)
				if err != nil {
					return err
				}
			}
			return nil
		},
	)
	return result, err
}

func (o *oVirtClient) AddClusterNetwork(clusterID ClusterID, networkID NetworkID, retries ...RetryStrategy) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if clusterID == "" {
		return newError(EBadArgument, "cluster ID cannot be empty")
	}
	if networkID == "" {
		return newError(EBadArgument, "network ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("attaching network %s to cluster %s", networkID, clusterID),
		o.logger,
		retries,
		func() error {
			netObj, err := ovirtsdk.NewNetworkBuilder().Id(string(networkID)).Build()
			if err != nil {
				return wrap(err, EUnidentified, "failed to build network reference")
			}
			_, err = o.conn.SystemService().ClustersService().ClusterService(string(clusterID)).NetworksService().Add().Network(netObj).Send()
			return err
		},
	)
}

func (o *oVirtClient) RemoveClusterNetwork(clusterID ClusterID, networkID NetworkID, retries ...RetryStrategy) error {
	retries = defaultRetries(retries, defaultWriteTimeouts(o))
	if clusterID == "" {
		return newError(EBadArgument, "cluster ID cannot be empty")
	}
	if networkID == "" {
		return newError(EBadArgument, "network ID cannot be empty")
	}

	return retry(
		fmt.Sprintf("detaching network %s from cluster %s", networkID, clusterID),
		o.logger,
		retries,
		func() error {
			_, err := o.conn.SystemService().ClustersService().ClusterService(string(clusterID)).NetworksService().NetworkService(string(networkID)).Remove().Send()
			return err
		},
	)
}

func (m *mockClient) ListClusterNetworks(clusterID ClusterID, _ ...RetryStrategy) ([]Network, error) {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.clusters[clusterID]; !ok {
		return nil, newError(ENotFound, "cluster with ID %s not found", clusterID)
	}
	attached := m.clusterNetworks[clusterID]
	result := make([]Network, 0, len(attached))
	for netID := range attached {
		if n, ok := m.networks[netID]; ok {
			result = append(result, n)
		}
	}
	return result, nil
}

func (m *mockClient) AddClusterNetwork(clusterID ClusterID, networkID NetworkID, _ ...RetryStrategy) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.clusters[clusterID]; !ok {
		return newError(ENotFound, "cluster with ID %s not found", clusterID)
	}
	if _, ok := m.networks[networkID]; !ok {
		return newError(ENotFound, "network with ID %s not found", networkID)
	}
	if m.clusterNetworks[clusterID] == nil {
		m.clusterNetworks[clusterID] = map[NetworkID]struct{}{}
	}
	m.clusterNetworks[clusterID][networkID] = struct{}{}
	return nil
}

func (m *mockClient) RemoveClusterNetwork(clusterID ClusterID, networkID NetworkID, _ ...RetryStrategy) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.clusters[clusterID]; !ok {
		return newError(ENotFound, "cluster with ID %s not found", clusterID)
	}
	if _, ok := m.clusterNetworks[clusterID][networkID]; !ok {
		return newError(ENotFound, "network %s is not attached to cluster %s", networkID, clusterID)
	}
	delete(m.clusterNetworks[clusterID], networkID)
	return nil
}
