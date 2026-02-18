/*
	Copyright 2026.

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

package controller

import (
	"context"
	cachev1 "github.com/ShettyGaurav/db-operator/api/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors" // Added this for IsNotFound
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// DbReconciler reconciles a Db object
type DbReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=cache.db.com,resources=dbs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=cache.db.com,resources=dbs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=cache.db.com,resources=dbs/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Db object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.21.0/pkg/reconcile
func (r *DbReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	l := logf.FromContext(ctx)
	db := &cachev1.Db{}
	err := r.Get(ctx, req.NamespacedName, db)
	if err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// username := db.Spec.User
	// password := db.Spec.Password
	dbname := db.Spec.DbName

	stsname := db.Spec.User + "-" + db.Spec.DbType + "-" + dbname
	foundSets := &appsv1.StatefulSet{}

	err = r.Get(ctx, types.NamespacedName{Name: stsname, Namespace: db.Namespace}, foundSets)
	if err != nil && errors.IsNotFound(err) {
		newSts := r.desiredStatefulSet(db, stsname)
		l.Info("Creating a new StatefulSet", "Namespace", newSts.Namespace, "Name", newSts.Name)
		if err := r.Create(ctx, newSts); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{Requeue: true}, nil
	} else if err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *DbReconciler) desiredStatefulSet(db *cachev1.Db, name string) *appsv1.StatefulSet {
	replicas := int32(1)
	labels := map[string]string{"app": "dboperator", "instance": db.Name}
	// var (
	// 	NameofDB         string
	// 	DB_VOLUME_NAME   string
	// 	DB_VOLUME_TARGET string
	// 	DB_IMAGE         string
	// 	VAR_USERNAME     string
	// 	VAR_PASSWORD     string
	// 	VAR_DB           string
	// )

	// if db.Spec.DbType == "postgresql" {
	// 	NameofDB = "postgres"
	// 	DB_VOLUME_TARGET = "/var/lib/postgresql"
	// 	DB_VOLUME_NAME = "postgres-data"
	// 	DB_IMAGE = "docker.io/library/postgres:" + db.Spec.Version
	// 	VAR_USERNAME = "POSTGRES_USER"
	// 	VAR_PASSWORD = "POSTGRES_PASSWORD"
	// 	VAR_DB = "POSTGRES_DB"
	// } else if db.Spec.DbType == "mongodb" {
	// 	NameofDB = "mongodb"
	// 	DB_IMAGE = "docker.io/library/mongo:" + db.Spec.Version
	// 	DB_VOLUME_NAME = "mongo-data"
	// 	DB_VOLUME_TARGET = "/data/db"
	// 	VAR_USERNAME = "MONGO_INITDB_ROOT_USERNAME"
	// 	VAR_PASSWORD = "MONGO_INITDB_ROOT_PASSWORD"
	// 	VAR_DB = "MONGO_INITDB_DATABASE"
	// } else if db.Spec.DbType == "redis" {
	// 	NameofDB = "redis"
	// 	DB_VOLUME_NAME = "redis-data"
	// 	DB_IMAGE = "docker.io/library/redis:" + db.Spec.Version
	// 	DB_VOLUME_TARGET = "/var/lib/redis/data"
	// 	VAR_USERNAME = "REDIS_USERNAME"
	// 	VAR_PASSWORD = "REDIS_PASSWORD"
	// 	VAR_DB = "REDIS_DB"
	// }

	meta, err := GetMetadata(db.Spec.DbType, db.Spec.Version)
	if err != nil {
		return nil
	}

	storage_size := resource.MustParse(db.Spec.Storage)
	return &appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: db.Namespace,
		},
		Spec: appsv1.StatefulSetSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			ServiceName: name,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					Tolerations: []corev1.Toleration{
						{
							Effect:   corev1.TaintEffectNoSchedule,
							Operator: corev1.TolerationOpExists,
						},
					},
					Containers: []corev1.Container{
						{
							Name:  meta.NameofDB,
							Image: meta.DB_IMAGE,
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      meta.DB_VOLUME_NAME,
									MountPath: meta.DB_VOLUME_TARGET,
								},
							},
							Env: []corev1.EnvVar{
								{Name: meta.VAR_USERNAME, Value: db.Spec.User},
								{Name: meta.VAR_PASSWORD, Value: db.Spec.Password},
								{Name: meta.VAR_DB, Value: db.Spec.DbName},
							},
						},
					},
				},
			},
			VolumeClaimTemplates: []corev1.PersistentVolumeClaim{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name: meta.DB_VOLUME_NAME,
					},
					Spec: corev1.PersistentVolumeClaimSpec{
						AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
						Resources: corev1.VolumeResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceStorage: storage_size,
							},
						},
					},
				},
			},
		},
	}
}

// SetupWithManager sets up the controller with the Manager.
func (r *DbReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&cachev1.Db{}).
		Named("db").
		Complete(r)
}
