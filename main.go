package main

import (
	"github.com/rancher/wrangler/pkg/apply"
	"github.com/rancher/wrangler/pkg/generated/controllers/core"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	configOverrides := &clientcmd.ConfigOverrides{}
	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)
	config, err := kubeConfig.ClientConfig()
	if err != nil {
		panic(err)
	}

	a, err := apply.NewForConfig(config)
	if err != nil {
		panic(err)
	}

	coreFactory, err := core.NewFactoryFromConfig(config)
	if err != nil {
		panic(err)
	}
	objects := generateObjects()
	err = a.WithDynamicLookup().WithCacheTypes(coreFactory.Core().V1().ConfigMap()).WithSetID("sample-id").ApplyObjects(objects...)
	if err != nil {
		panic(err)
	}
}

func generateObjects() []runtime.Object {
	return []runtime.Object{
		&corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "example-configmap-default",
				Namespace: "default",
			},
			Data: map[string]string{
				"key": "value",
			},
		},
		&corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "example-configmap-kube-system",
				Namespace: "kube-system",
			},
			Data: map[string]string{
				"key": "value",
			},
		},
		&corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "example-configmap2-default",
				Namespace: "default",
			},
			Data: map[string]string{
				"key": "value",
			},
		},
	}
}
