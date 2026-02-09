package controller

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	webappv1 "github.com/Edoalon/Kubernetis_Operator/api/v1"
)

type VibeReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=webapp.my.vibe,resources=vibes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=webapp.my.vibe,resources=vibes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;create;update;patch;delete

func (r *VibeReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// 1. נביא את ה-Vibe מהקלאסטר
	vibe := &webappv1.Vibe{}
	err := r.Get(ctx, req.NamespacedName, vibe)
	if err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// 2. נבחר איזה Image להריץ לפי ה-Mood
	var imageToRun string
	switch vibe.Spec.Mood {
	case "Party":
		// מריץ משחק 2048 בדפדפן
		imageToRun = "alexwhen/docker-2048"
	case "Angry":
		// מריץ שרת Apache פשוט
		imageToRun = "httpd:alpine"
	case "Chill":
		// מריץ Nginx רגיל
		imageToRun = "nginx:alpine"
	default:
		// ברירת מחדל
		imageToRun = "nginx:alpine"
	}

	// משתנה עזר לתיקון בעיית ההרשאות
	falseVar := false

	// 3. יצירה או עדכון של ה-Deployment
	deploy := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      vibe.Name + "-app",
			Namespace: vibe.Namespace,
		},
	}

	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, deploy, func() error {
		// הגדרת ה-Owner
		if err := ctrl.SetControllerReference(vibe, deploy, r.Scheme); err != nil {
			return err
		}
		// --- תיקון השגיאה: ביטול BlockOwnerDeletion ---
		deploy.OwnerReferences[0].BlockOwnerDeletion = &falseVar
		// ---------------------------------------------

		// עדכון מספר הרפליקות
		replicas := vibe.Spec.Intensity
		if replicas < 1 { replicas = 1 }
		deploy.Spec.Replicas = &replicas

		// עדכון ה-Label Selector
		deploy.Spec.Selector = &metav1.LabelSelector{
			MatchLabels: map[string]string{"app": vibe.Name},
		}

		// עדכון ה-Pod Template
		deploy.Spec.Template.ObjectMeta.Labels = map[string]string{"app": vibe.Name}
		deploy.Spec.Template.Spec.Containers = []corev1.Container{
			{
				Name:  "main-container",
				Image: imageToRun,
				Ports: []corev1.ContainerPort{{ContainerPort: 80}},
			},
		}
		return nil
	})

	if err != nil {
		log.Error(err, "Failed to create or update Deployment")
		return ctrl.Result{}, err
	}

	// 4. יצירה או עדכון של ה-Service
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      vibe.Name + "-svc",
			Namespace: vibe.Namespace,
		},
	}

	_, err = controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		if err := ctrl.SetControllerReference(vibe, svc, r.Scheme); err != nil {
			return err
		}
		// --- תיקון השגיאה גם ב-Service ---
		svc.OwnerReferences[0].BlockOwnerDeletion = &falseVar
		// ---------------------------------
		
		svc.Spec.Selector = map[string]string{"app": vibe.Name}
		svc.Spec.Type = corev1.ServiceTypeClusterIP
		
		if len(svc.Spec.Ports) == 0 {
			svc.Spec.Ports = []corev1.ServicePort{{Port: 80, TargetPort: intstr.FromInt(80)}}
		}
		return nil
	})

	if err != nil {
		log.Error(err, "Failed to create or update Service")
		return ctrl.Result{}, err
	}

	log.Info("🔄 Vibe synced", "Mood", vibe.Spec.Mood, "Image", imageToRun, "Replicas", vibe.Spec.Intensity)
	return ctrl.Result{}, nil
}

func (r *VibeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&webappv1.Vibe{}).
		Owns(&appsv1.Deployment{}).
		Complete(r)
}