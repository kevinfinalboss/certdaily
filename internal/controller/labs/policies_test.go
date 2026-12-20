package labs

import (
	"encoding/json"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func isolationSpec(t *testing.T, provider string) string {
	t.Helper()
	r := &LabSessionReconciler{Config: Config{
		LabsNamespace:    "certdaily-labs",
		GatewayProvider:  provider,
		GatewayName:      "certdaily",
		GatewayNamespace: "certdaily",
	}}
	for _, o := range r.ciliumPolicies("lab-abc", nil) {
		if o.GetName() == labNetPolicy {
			raw, err := json.Marshal(o.(*unstructured.Unstructured).Object["spec"])
			if err != nil {
				t.Fatal(err)
			}
			return string(raw)
		}
	}
	t.Fatal("no isolation policy")
	return ""
}

func TestIsolationFollowsTheGatewayProvider(t *testing.T) {
	envoy := isolationSpec(t, GatewayEnvoy)
	for _, want := range []string{`"envoy-gateway-system"`, `"10080"`, `"world"`, `"kube-apiserver"`} {
		if !strings.Contains(envoy, want) {
			t.Errorf("envoy policy lacks %s: %s", want, envoy)
		}
	}

	cilium := isolationSpec(t, GatewayCilium)
	if !strings.Contains(cilium, `"fromEntities":["ingress"]`) {
		t.Errorf("cilium policy does not let the Gateway in: %s", cilium)
	}
	for _, unwanted := range []string{"envoy-gateway-system", "10080"} {
		if strings.Contains(cilium, unwanted) {
			t.Errorf("cilium policy mentions %s: %s", unwanted, cilium)
		}
	}
	for _, want := range []string{`"egressDeny"`, `"ingressDeny"`, `"kube-dns"`} {
		if !strings.Contains(cilium, want) {
			t.Errorf("cilium policy lacks %s: %s", want, cilium)
		}
	}
}
