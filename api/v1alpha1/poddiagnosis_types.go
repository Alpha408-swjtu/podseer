/*
Copyright 2026 Alpha408-swjtu.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
)

// DiagnosisPhase 是 PodDiagnosis 的生命周期阶段。
// +kubebuilder:validation:Enum=Pending;Collecting;Analyzing;Succeeded;Failed
type DiagnosisPhase string

const (
	PhasePending    DiagnosisPhase = "Pending"
	PhaseCollecting DiagnosisPhase = "Collecting"
	PhaseAnalyzing  DiagnosisPhase = "Analyzing"
	PhaseSucceeded  DiagnosisPhase = "Succeeded"
	PhaseFailed     DiagnosisPhase = "Failed"
)

// Confidence 表示证据对诊断结论的支持程度。
// +kubebuilder:validation:Enum=high;medium;low;unknown
type Confidence string

const (
	ConfidenceHigh    Confidence = "high"
	ConfidenceMedium  Confidence = "medium"
	ConfidenceLow     Confidence = "low"
	ConfidenceUnknown Confidence = "unknown"
)

// EvidenceSource 表示证据的来源。
// +kubebuilder:validation:Enum=pod-status;event;container-log
type EvidenceSource string

const (
	EvidenceSourcePodStatus    EvidenceSource = "pod-status"
	EvidenceSourceEvent        EvidenceSource = "event"
	EvidenceSourceContainerLog EvidenceSource = "container-log"
)

// Evidence 是一条有大小限制、可被引用的排障证据。
type Evidence struct {
	// ID 是 diagnosis.evidenceRefs 引用的稳定标识，例如 "E1"。
	ID string `json:"id"`

	// Source 表示这条证据的来源。
	Source EvidenceSource `json:"source"`

	// Container 是这条证据对应的容器，不适用时为空。
	// +optional
	Container string `json:"container,omitempty"`

	// Message 是（已脱敏的）证据内容。
	Message string `json:"message"`

	// ObservedAt 是采集这条证据的时间。
	ObservedAt metav1.Time `json:"observedAt"`
}

// Suggestion 是建议的后续排查步骤。
// 仅供建议，Operator 不会自动执行。
type Suggestion struct {
	// Description 说明要检查什么。
	Description string `json:"description"`

	// Command 是可选的 kubectl 建议命令，绝不会被自动执行。
	// +optional
	Command string `json:"command,omitempty"`
}

// Diagnosis 是 Analyzer 生成的结构化诊断结果。
type Diagnosis struct {
	// Summary 是简短结论。
	Summary string `json:"summary"`

	// LikelyCause 是最可能的原因。
	LikelyCause string `json:"likelyCause"`

	// Confidence 表示诊断结论的证据支持程度。
	Confidence Confidence `json:"confidence"`

	// EvidenceRefs 必须引用已存在的 evidence[].id。
	// +listType=set
	EvidenceRefs []string `json:"evidenceRefs"`

	// Suggestions 是可选的下步排查建议。
	// +optional
	Suggestions []Suggestion `json:"suggestions,omitempty"`
}

// PodDiagnosisSpec 定义 PodDiagnosis 的期望状态。
type PodDiagnosisSpec struct {
	// PodName 是同一 namespace 中目标 Pod 的名称。
	// +kubebuilder:validation:MinLength=1
	PodName string `json:"podName"`

	// ContainerName 只检查指定的一个容器；为空时检查所有容器。
	// +optional
	ContainerName string `json:"containerName,omitempty"`

	// Reason 是调用方提供的可选触发原因。
	// +optional
	Reason string `json:"reason,omitempty"`

	// IncludeLogs 显式开启后才会读取容器日志。
	// +optional
	// +kubebuilder:default=false
	IncludeLogs bool `json:"includeLogs,omitempty"`

	// TTLSecondsAfterFinished 是进入终态后清理前的等待时间。
	// +optional
	// +kubebuilder:default=86400
	// +kubebuilder:validation:Minimum=0
	TTLSecondsAfterFinished *int32 `json:"ttlSecondsAfterFinished,omitempty"`
}

// PodDiagnosisStatus 定义 PodDiagnosis 的观测状态。
type PodDiagnosisStatus struct {
	// ObservedPodUID 把本次诊断绑定到实际检查过的 Pod UID。
	// +optional
	ObservedPodUID types.UID `json:"observedPodUID,omitempty"`

	// Phase 是当前生命周期阶段。
	// +optional
	Phase DiagnosisPhase `json:"phase,omitempty"`

	// FailureSignature 是用于去重的稳定故障特征。
	// +optional
	FailureSignature string `json:"failureSignature,omitempty"`

	// Evidence 是本次诊断采集的、受限且已脱敏的证据。
	// +optional
	Evidence []Evidence `json:"evidence,omitempty"`

	// Diagnosis 是 Analyzer 生成的结构化诊断结果。
	// +optional
	Diagnosis *Diagnosis `json:"diagnosis,omitempty"`

	// Attempts 是已调用 Analyzer 的次数。
	// +optional
	Attempts int32 `json:"attempts,omitempty"`

	// Provider 是 Analyzer 提供方名称，不包含任何凭据。
	// +optional
	Provider string `json:"provider,omitempty"`

	// Model 是 Analyzer 使用的模型名称。
	// +optional
	Model string `json:"model,omitempty"`

	// Conditions 表示 PodDiagnosis 当前的各项状态条件。
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// StartedAt 是开始处理诊断的时间。
	// +optional
	StartedAt *metav1.Time `json:"startedAt,omitempty"`

	// CompletedAt 是进入终态的时间。
	// +optional
	CompletedAt *metav1.Time `json:"completedAt,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=pd
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="Pod",type=string,JSONPath=".spec.podName"
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=".metadata.creationTimestamp"

// PodDiagnosis 是 poddiagnoses API 的 Schema。
type PodDiagnosis struct {
	metav1.TypeMeta `json:",inline"`

	// metadata 是标准对象元数据。
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec 定义 PodDiagnosis 的期望状态。
	// +required
	Spec PodDiagnosisSpec `json:"spec"`

	// status 定义 PodDiagnosis 的观测状态。
	// +optional
	Status PodDiagnosisStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// PodDiagnosisList 包含 PodDiagnosis 列表。
type PodDiagnosisList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []PodDiagnosis `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &PodDiagnosis{}, &PodDiagnosisList{})
		return nil
	})
}
