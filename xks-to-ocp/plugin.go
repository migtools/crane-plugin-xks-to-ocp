package xkstoocp

import (
	"github.com/konveyor/crane-lib/transform"
	"github.com/migtools/crane-plugin-xks-to-ocp/xks-to-ocp/aks"
)

const PluginVersion = "v0.0.0"

// Plugin is the Crane transform plugin for migrations from XKS to OpenShift.
type Plugin struct{}

func (p *Plugin) Metadata() transform.PluginMetadata {
	return transform.PluginMetadata{
		Name:            "xKStoOCPPlugin",
		Version:         PluginVersion,
		RequestVersion:  []transform.Version{transform.V1},
		ResponseVersion: []transform.Version{transform.V1},
		OptionalFields:  aks.OptionalFields(),
	}
}

func (p *Plugin) Run(req transform.PluginRequest) (transform.PluginResponse, error) {
	return aks.Run(req)
}
