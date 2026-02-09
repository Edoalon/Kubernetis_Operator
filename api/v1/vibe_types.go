package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime" // הוספתי את זה כי זה קריטי לפונקציות למטה
)

// +kubebuilder:object:generate=true
// VibeSpec defines the desired state of Vibe
type VibeSpec struct {
	// המצב רוח שבו אנחנו רוצים שהקלאסטר יהיה (למשל Party או Chill)
	Mood string `json:"mood"`

	// עוצמת הווייב - מספר בין 1 ל-10
	Intensity int32 `json:"intensity"`
}

// +kubebuilder:object:generate=true
// VibeStatus defines the observed state of Vibe.
type VibeStatus struct {
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Vibe is the Schema for the vibes API
type Vibe struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   VibeSpec   `json:"spec"`
	Status VibeStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// VibeList contains a list of Vibe
type VibeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Vibe `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Vibe{}, &VibeList{})
}

// =================================================================
// חלק זה הוסף ידנית כדי לעקוף את הצורך ב-make generate
// =================================================================

// DeepCopyInto מעתיק את כל השדות מ-in ל-out
func (in *Vibe) DeepCopyInto(out *Vibe) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ObjectMeta.DeepCopyInto(&out.ObjectMeta)
	out.Spec = in.Spec
	in.Status.DeepCopyInto(&out.Status)
}

// DeepCopy יוצר עותק חדש של Vibe
func (in *Vibe) DeepCopy() *Vibe {
	if in == nil {
		return nil
	}
	out := new(Vibe)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject הוא המימוש ש-Kubernetes דורש
func (in *Vibe) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopyInto מעתיק רשימה
func (in *VibeList) DeepCopyInto(out *VibeList) {
	*out = *in
	out.TypeMeta = in.TypeMeta
	in.ListMeta.DeepCopyInto(&out.ListMeta)
	if in.Items != nil {
		in, out := &in.Items, &out.Items
		*out = make([]Vibe, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
}

// DeepCopy יוצר עותק חדש של רשימה
func (in *VibeList) DeepCopy() *VibeList {
	if in == nil {
		return nil
	}
	out := new(VibeList)
	in.DeepCopyInto(out)
	return out
}

// DeepCopyObject לרשימה
func (in *VibeList) DeepCopyObject() runtime.Object {
	if c := in.DeepCopy(); c != nil {
		return c
	}
	return nil
}

// DeepCopyInto לסטטוס (חשוב בגלל ה-Slice של Conditions)
func (in *VibeStatus) DeepCopyInto(out *VibeStatus) {
	*out = *in
	if in.Conditions != nil {
		in, out := &in.Conditions, &out.Conditions
		*out = make([]metav1.Condition, len(*in))
		for i := range *in {
			(*in)[i].DeepCopyInto(&(*out)[i])
		}
	}
}