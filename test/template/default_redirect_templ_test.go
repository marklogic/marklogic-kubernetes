package template_test

import (
	"path/filepath"
	"testing"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
)

func TestTemplateTestHAproxyDefaultRedirect(t *testing.T) {
	helmChartPath, err := filepath.Abs("../../charts")
	releaseName := "haproxy"
	require.NoError(t, err)

	render := func(values map[string]string) string {
		options := &helm.Options{
			SetValues:      values,
			KubectlOptions: k8s.NewKubectlOptions("", "", ""),
		}

		output, err := helm.RenderTemplateE(t, options, helmChartPath, releaseName, []string{"templates/configmap-haproxy.yaml"})
		require.NoError(t, err, "Error when render HAProxy Configmap")

		var configmap corev1.ConfigMap
		helm.UnmarshalK8SYaml(t, output, &configmap)
		return configmap.Data["haproxy.cfg"]
	}

	// no redirect by default
	config := render(map[string]string{
		"haproxy.enabled":           "true",
		"haproxy.pathbased.enabled": "true",
	})
	require.NotContains(t, config, "http-request redirect")

	// configured redirect applies to the bare path only
	config = render(map[string]string{
		"haproxy.enabled":                   "true",
		"haproxy.pathbased.enabled":         "true",
		"haproxy.pathbased.defaultRedirect": "/adminUI/",
	})
	require.Contains(t, config, "http-request redirect location /adminUI/ code 302 if { path / }")

	// ignored when path based routing is disabled
	config = render(map[string]string{
		"haproxy.enabled":                   "true",
		"haproxy.pathbased.defaultRedirect": "/adminUI/",
	})
	require.NotContains(t, config, "http-request redirect")
}
