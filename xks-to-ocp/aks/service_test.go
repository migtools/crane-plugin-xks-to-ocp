package aks

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/konveyor/crane-lib/transform"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

func storeService(t *testing.T, name string) transform.PluginRequest {
	t.Helper()
	data, err := os.ReadFile("../../testdata/aks-store-demo/export/" + name + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	data, err = yaml.YAMLToJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	var obj unstructured.Unstructured
	if err := obj.UnmarshalJSON(data); err != nil {
		t.Fatal(err)
	}
	return transform.PluginRequest{Unstructured: obj}
}

func TestConvertStoreFront(t *testing.T) {
	req := storeService(t, "store-front")
	// The fixture omits allocated ports. Exercise a live-style port and preserve an unrelated annotation.
	req.Object["spec"].(map[string]any)["ports"].([]any)[0].(map[string]any)["nodePort"] = int64(30080)
	annotations := req.GetAnnotations()
	annotations["example.com/keep"] = "yes"
	req.SetAnnotations(annotations)

	response, err := Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if response.IsWhiteOut || len(response.NewResources) > 0 {
		t.Fatal("expected only patches")
	}
	input, err := req.Unstructured.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	output, err := response.Patches.Apply(input)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte(`{"apiVersion":"v1","kind":"Service","metadata":{"name":"store-front","namespace":"aks-store-demo","annotations":{"example.com/keep":"yes"}},"spec":{"type":"ClusterIP","internalTrafficPolicy":"Cluster","ipFamilies":["IPv4"],"ipFamilyPolicy":"SingleStack","ports":[{"name":"http","port":80,"protocol":"TCP","targetPort":8080}],"selector":{"app":"store-front"},"sessionAffinity":"None"}}`)
	if !bytes.Equal(canonicalJSON(t, output), canonicalJSON(t, want)) {
		t.Fatalf("unexpected output:\n%s\nwant:\n%s", output, want)
	}
	repeat, err := Run(req)
	if err != nil {
		t.Fatal(err)
	}
	firstPatch, err := json.Marshal(response.Patches)
	if err != nil {
		t.Fatal(err)
	}
	secondPatch, err := json.Marshal(repeat.Patches)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstPatch, secondPatch) {
		t.Fatal("repeated transform produced different patches")
	}
	if err := req.Unstructured.UnmarshalJSON(output); err != nil {
		t.Fatal(err)
	}
	assertUnchanged(t, req)
}

func TestPreserveUnselectedServices(t *testing.T) {
	t.Run("unrelated Store Demo Service", func(t *testing.T) {
		assertUnchanged(t, storeService(t, "store-admin"))
	})
	for _, tc := range []struct {
		name   string
		change func(*transform.PluginRequest)
	}{
		{"preserve option", func(req *transform.PluginRequest) {
			req.Extras = map[string]string{azureInternalLoadBalancerOption: "preserve"}
		}},
		{"public Azure load balancer", func(req *transform.PluginRequest) {
			req.SetAnnotations(map[string]string{azureInternalLoadBalancer: "false"})
		}},
		{"another Azure annotation", func(req *transform.PluginRequest) {
			req.SetAnnotations(map[string]string{azureInternalLoadBalancer: "true", azureServiceAnnotationPrefix + "load-balancer-internal-subnet": "example"})
		}},
		{"external IP", func(req *transform.PluginRequest) {
			req.Object["spec"].(map[string]any)["externalIPs"] = []any{"192.0.2.10"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := storeService(t, "store-front")
			tc.change(&req)
			assertUnchanged(t, req)
		})
	}
}

func assertUnchanged(t *testing.T, req transform.PluginRequest) {
	t.Helper()
	response, err := Run(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(response.Patches) > 0 || response.IsWhiteOut || len(response.NewResources) > 0 {
		t.Fatalf("expected no changes, got %+v", response)
	}
}

func canonicalJSON(t *testing.T, data []byte) []byte {
	t.Helper()
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	result, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
