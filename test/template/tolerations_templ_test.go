package template_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	"github.com/gruntwork-io/terratest/modules/random"
)

func TestChartTemplateTolerations(t *testing.T) {

	// Path to the helm chart we will test
	helmChartPath, err := filepath.Abs("../../charts")
	releaseName := "tolerations"
	t.Log(helmChartPath, releaseName)
	require.NoError(t, err)

	namespaceName := "ml-" + strings.ToLower(random.UniqueId())
	t.Logf("Namespace: %s\n", namespaceName)

	testCases := []struct {
		name     string
		values   map[string]string
		expected []corev1.Toleration
	}{
		{
			name:     "no tolerations by default",
			values:   map[string]string{},
			expected: nil,
		},
		{
			name: "tolerations set",
			values: map[string]string{
				"tolerations[0].key":      "dedicated",
				"tolerations[0].operator": "Equal",
				"tolerations[0].value":    "marklogic",
				"tolerations[0].effect":   "NoSchedule",
			},
			expected: []corev1.Toleration{{
				Key:      "dedicated",
				Operator: corev1.TolerationOpEqual,
				Value:    "marklogic",
				Effect:   corev1.TaintEffectNoSchedule,
			}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			options := &helm.Options{
				SetValues:      tc.values,
				KubectlOptions: k8s.NewKubectlOptions("", "", namespaceName),
			}

			// render the template
			output := helm.RenderTemplate(t, options, helmChartPath, releaseName, []string{"templates/statefulset.yaml"})

			var statefulset appsv1.StatefulSet
			helm.UnmarshalK8SYaml(t, output, &statefulset)

			require.Equal(t, tc.expected, statefulset.Spec.Template.Spec.Tolerations)
		})
	}
}
