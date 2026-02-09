package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime" // הוספתי את זה כי זה קריטי לפונקציות למטה
)

// +kubebuilder:object:generate=true
// VibeSpec defines the desired state of Vibe
type GreetSpec struct {
	// המצב רוח שבו אנחנו רוצים שהקלאסטר יהיה (למשל Party או Chill)
	message string `json:"message"`
}

// +kubebuilder:object:generate=true
// VibeStatus defines the observed state of Vibe.
type GreetStatus struct {
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Vibe is the Schema for the vibes API
type Greet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GreetSpec   `json:"spec"`
	Status GreetStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// VibeList contains a list of Vibe
type GreetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Greet `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Greet{}, &GreetList{})
}

// =================================================================
// חלק זה הוסף ידנית כדי לעקוף את הצורך ב-make generate
// =================================================================

// DeepCopyInto מעתיק את כל השדות מ-in ל-out
func (in *Greet) DeepCopyInto(out *Greet) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	out.Spec = in.Spec
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy יוצר עותק חדש של Vibe
func (in *Greet) DeepCopy() *Greet {
	if in == nil {
		return nil
	}
	out := new(Greet)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject הוא המימוש ש-Kubernetes דורש
func (in *Greet) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopyInto מעתיק רשימה
func (in *GreetList) DeepCopyInto(out *GreetList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		in, out := &in.Items, &out.Items
		*out = make([]Greet, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
}

// DeepCopy יוצר עותק חדש של רשימה
func (in *GreetList) DeepCopy() *GreetList {
	if in == nil {
		return nil
	}
	out := new(GreetList)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject לרשימה
func (in *GreetList) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopyInto לסטטוס (חשוב בגלל ה-Slice של Conditions)
func (in *GreetStatus) DeepCopyInto(out *GreetStatus) {
	*out = *in
	if in.Conditions != nil {
		in, out := &in.Conditions, &out.Conditions
		*out = make([]metav1.Condition, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
}