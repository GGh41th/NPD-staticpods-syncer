package utils

import (
	"bytes"
	"fmt"
	"io"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/yaml"
)

// ExtractPod checks if the file is structured as a pod
// manifest and if tha's true it will return the Pod's
// Namespaced Name.
func ExtractPod(name string, data []byte) (bool, types.NamespacedName) {

	dec := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(data), 4096)
	p := &corev1.Pod{}

	// Note that a manfiest could contain mutliple json/yaml documents,
	// but since kubelet only considers the first json/yaml document
	// we decode only the first object , wether it's valid or not , in
	// order to mimic kubelet's behaviour.
	if err := dec.Decode(p); err != nil {
		if err != io.EOF {
			// Probably a JSON/YAML sytnax error
			fmt.Printf("file with err %v \n", err)
			return false, types.NamespacedName{}
		}
		fmt.Printf("file with eof %q \n", name)
	}
	if p.APIVersion == "v1" && p.Kind == "Pod" && p.Name != "" {
		if p.Namespace == "" {
			p.Namespace = "default"
		}
		return true, types.NamespacedName{Namespace: p.Namespace, Name: p.Name}
	}
	return false, types.NamespacedName{}
}
