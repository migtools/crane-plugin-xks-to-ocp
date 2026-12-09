package aks

import (
	"encoding/json"
	"fmt"
	"strings"

	jsonpatch "github.com/evanphx/json-patch"
	"github.com/konveyor/crane-lib/transform"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

const (
	azureServiceAnnotationPrefix    = "service.beta.kubernetes.io/azure-"
	azureInternalLoadBalancer       = azureServiceAnnotationPrefix + "load-balancer-internal"
	azureInternalLoadBalancerOption = "azure-internal-load-balancer"
)

type patchOperation struct {
	Op    string `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value,omitempty"`
}

// OptionalFields describes the options for AKS Service transformations.
func OptionalFields() []transform.OptionalFields {
	return []transform.OptionalFields{{
		FlagName: azureInternalLoadBalancerOption,
		Help:     "Convert supported Azure internal LoadBalancer Services to ClusterIP by default. Set preserve to leave them unchanged.",
		Example:  "preserve",
	}}
}

// Run applies the selected AKS transformations to a resource.
func Run(req transform.PluginRequest) (transform.PluginResponse, error) {
	switch value := req.Extras[azureInternalLoadBalancerOption]; value {
	case "", "cluster-ip":
		return azureInternalLoadBalancerToClusterIP(req)
	case "preserve":
		return transform.PluginResponse{}, nil
	default:
		return transform.PluginResponse{}, fmt.Errorf("%s: unsupported value %q, use cluster-ip or preserve", azureInternalLoadBalancerOption, value)
	}
}

func azureInternalLoadBalancerToClusterIP(req transform.PluginRequest) (transform.PluginResponse, error) {
	if req.GetAPIVersion() != "v1" || req.GetKind() != "Service" {
		return transform.PluginResponse{}, nil
	}
	annotations := req.GetAnnotations()
	if annotations[azureInternalLoadBalancer] != "true" {
		return transform.PluginResponse{}, nil
	}
	for name := range annotations {
		if name != azureInternalLoadBalancer && strings.HasPrefix(name, azureServiceAnnotationPrefix) {
			return transform.PluginResponse{}, nil
		}
	}

	spec, _, _ := unstructured.NestedMap(req.Object, "spec")
	if spec["type"] != "LoadBalancer" {
		return transform.PluginResponse{}, nil
	}
	// Services with externalIPs need a separate exposure decision.
	if externalIPs, found := spec["externalIPs"]; found && externalIPs != nil {
		ips, ok := externalIPs.([]any)
		if !ok || len(ips) > 0 {
			return transform.PluginResponse{}, nil
		}
	}

	operations := []patchOperation{
		{Op: "replace", Path: "/spec/type", Value: "ClusterIP"},
		{Op: "remove", Path: "/metadata/annotations/service.beta.kubernetes.io~1azure-load-balancer-internal"},
	}
	for _, field := range []string{
		"allocateLoadBalancerNodePorts", "externalTrafficPolicy", "healthCheckNodePort",
		"loadBalancerClass", "loadBalancerIP", "loadBalancerSourceRanges",
	} {
		if _, found := spec[field]; found {
			operations = append(operations, patchOperation{Op: "remove", Path: "/spec/" + field})
		}
	}
	ports, _ := spec["ports"].([]any)
	for i, entry := range ports {
		if port, ok := entry.(map[string]any); ok {
			if _, found := port["nodePort"]; found {
				operations = append(operations, patchOperation{Op: "remove", Path: fmt.Sprintf("/spec/ports/%d/nodePort", i)})
			}
		}
	}

	data, err := json.Marshal(operations)
	if err != nil {
		return transform.PluginResponse{}, err
	}
	patch, err := jsonpatch.DecodePatch(data)
	if err != nil {
		return transform.PluginResponse{}, err
	}
	return transform.PluginResponse{Patches: patch}, nil
}
