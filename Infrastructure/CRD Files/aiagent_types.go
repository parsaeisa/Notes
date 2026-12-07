package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// AIAgentSpec defines the desired state of AIAgent
type AIAgentSpec struct {
	ModelName  string   `json:"modelName"`
	NatsStream string   `json:"natsStream"`
	Replicas   *int32   `json:"replicas,omitempty"`
	Tools      []string `json:"tools,omitempty"`
}

// AIAgentStatus defines the observed state of AIAgent
type AIAgentStatus struct {
	ReadyReplicas int32  `json:"readyReplicas"`
	Phase         string `json:"phase"` // e.g., "Provisioning", "Running", "Failed"
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

type AIAgent struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AIAgentSpec   `json:"spec,omitempty"`
	Status AIAgentStatus `json:"status,omitempty"`
}