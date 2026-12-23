/*
Copyright 2023-2025 Huawei Technologies Co., Ltd.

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

/*
Package controllers is using for reconcile AscendJob.
*/

package v1

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	commonv1 "github.com/kubeflow/common/pkg/apis/common/v1"
	"github.com/kubeflow/common/pkg/controller.v1/common"
	"github.com/kubeflow/common/pkg/controller.v1/control"
	"github.com/kubeflow/common/pkg/util"
	"golang.org/x/time/rate"
	appv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/api/core/v1"
	k8serr "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"
	"volcano.sh/apis/pkg/apis/batch/v1alpha1"
	"volcano.sh/apis/pkg/apis/scheduling/v1beta1"
	"volcano.sh/apis/pkg/client/clientset/versioned"
	"volcano.sh/apis/pkg/client/informers/externalversions"

	"ascend-common/api"
	"ascend-common/common-utils/hwlog"
	mindxdlv1 "ascend-operator/pkg/api/v1"
	"ascend-operator/pkg/controllers/scaling"
	"ascend-operator/pkg/ranktable"
	"ascend-operator/pkg/ranktable/generator"
	"ascend-operator/pkg/ranktable/utils"
)

// NewReconciler new reconciler for AscendJob
func NewReconciler(mgr manager.Manager, enableGangScheduling bool, jobScanInterval int) *ASJobReconciler {
	r := &ASJobReconciler{
		Client:          mgr.GetClient(),
		Scheme:          mgr.GetScheme(),
		apiReader:       mgr.GetAPIReader(),
		recorder:        mgr.GetEventRecorderFor(api.ControllerName),
		jobScanInterval: getJobScanInterval(jobScanInterval),
	}

	cfg := mgr.GetConfig()
	kubeClientSet := kubernetes.NewForConfigOrDie(cfg)
	volcanoClientSet := versioned.NewForConfigOrDie(cfg)
	volInformerFactory := externalversions.NewSharedInformerFactory(volcanoClientSet, 0)
	pgLister := volInformerFactory.Scheduling().V1beta1().PodGroups().Lister()
	volInformerFactory.Start(wait.NeverStop)
	sharedInformers := informers.NewSharedInformerFactory(kubeClientSet, 0)
	priorityClassInformer := sharedInformers.Scheduling().V1beta1().PriorityClasses()
	r.scaler = scaling.New(kubeClientSet, pgLister)
	r.JobController = common.JobController{
		Controller:          r,
		Config:              common.JobControllerConfiguration{EnableGangScheduling: enableGangScheduling},
		WorkQueue:           workqueue.NewRateLimitingQueue(workqueue.DefaultControllerRateLimiter()),
		Recorder:            r.recorder,
		KubeClientSet:       kubeClientSet,
		VolcanoClientSet:    volcanoClientSet,
		PriorityClassLister: priorityClassInformer.Lister(),
		PodControl:          control.RealPodControl{KubeClient: kubeClientSet, Recorder: r.recorder},
		ServiceControl:      control.RealServiceControl{KubeClient: kubeClientSet, Recorder: r.recorder},
	}

	return r
}

// ASJobReconciler reconciles a AscendJob object
type ASJobReconciler struct {
	common.JobController
	client.Client
	Scheme    *runtime.Scheme
	recorder  record.EventRecorder
	apiReader client.Reader
	scaler    *scaling.Controller
	// versions stores the current pod version of each job, keyed by job UID
	versions sync.Map
	// backoffLimits stores the backoff limit of each job, keyed by job UID
	backoffLimits sync.Map
	// rtGenerators stores the rank table generator of each job, keyed by job UID
	rtGenerators sync.Map
	batchMgr     batchCreateManager
	// jobScanInterval is the scan interval for cleaning up completed job info (in seconds).
	jobScanInterval int
	// ttlRequeues carries per-job TTL requeue durations keyed by job key
	ttlRequeues sync.Map
}

// getVersion returns the cached pod version of the job.
func (r *ASJobReconciler) getVersion(uid types.UID) (int32, bool) {
	value, ok := r.versions.Load(uid)
	if !ok {
		return 0, false
	}
	version, ok := value.(int32)
	return version, ok
}

// setVersion updates the cached pod version of the job.
func (r *ASJobReconciler) setVersion(uid types.UID, version int32) {
	r.versions.Store(uid, version)
}

// getBackoffLimit returns the cached backoff limit of the job.
func (r *ASJobReconciler) getBackoffLimit(uid types.UID) (int32, bool) {
	value, ok := r.backoffLimits.Load(uid)
	if !ok {
		return 0, false
	}
	backoffLimit, ok := value.(int32)
	return backoffLimit, ok
}

// setBackoffLimit updates the cached backoff limit of the job.
func (r *ASJobReconciler) setBackoffLimit(uid types.UID, backoffLimit int32) {
	r.backoffLimits.Store(uid, backoffLimit)
}

// getRankTableGenerator returns the rank table generator of the job.
func (r *ASJobReconciler) getRankTableGenerator(uid types.UID) (generator.RankTableGenerator, bool) {
	value, ok := r.rtGenerators.Load(uid)
	if !ok {
		return nil, false
	}
	rtg, ok := value.(generator.RankTableGenerator)
	return rtg, ok
}

// setRankTableGenerator caches the rank table generator of the job.
func (r *ASJobReconciler) setRankTableGenerator(uid types.UID, rtg generator.RankTableGenerator) {
	r.rtGenerators.Store(uid, rtg)
}

// removeRankTableGenerator removes the rank table generator of the job and deletes its rank table file.
func (r *ASJobReconciler) removeRankTableGenerator(uid types.UID) {
	value, ok := r.rtGenerators.LoadAndDelete(uid)
	if !ok {
		return
	}
	rtg, ok := value.(generator.RankTableGenerator)
	if !ok {
		return
	}
	if err := rtg.DeleteFile(); err != nil {
		hwlog.RunLog.Errorf("failed to delete ranktable, err: %v", err)
	}
}

// cleanupJobCache removes all cached states of a job: pod version, backoff limit, pending TTL requeue
// and the rank table generator (together with its file).
func (r *ASJobReconciler) cleanupJobCache(uid types.UID, jobKey string) {
	r.removeRankTableGenerator(uid)
	r.versions.Delete(uid)
	r.backoffLimits.Delete(uid)
	r.ttlRequeues.Delete(jobKey)
}

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// Modify the Reconcile function to compare the state specified by
// the AscendJob object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
func (r *ASJobReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if r == nil {
		return ctrl.Result{}, errors.New("nil pointer")
	}
	if r.isJobDecorator(ctx, req) {
		return ctrl.Result{}, nil
	}
	ascendjob := &mindxdlv1.AscendJob{}
	if err := r.Get(ctx, req.NamespacedName, ascendjob); err != nil {
		if k8serr.IsNotFound(err) {
			hwlog.RunLog.Debugf("unable to fetch Job<%s>, err: %s", req.NamespacedName, err)
		} else {
			hwlog.RunLog.Errorf("unable to fetch Job<%s>, err: %s", req.NamespacedName, err)
		}
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if err := r.validateJob(ascendjob); err != nil {
		hwlog.RunLog.Errorf("Job<%s> failed validation, err: %v", req.NamespacedName, err)
		if err := util.UpdateJobConditions(&ascendjob.Status, commonv1.JobFailed, jobValidFailedReason,
			fmt.Sprintf("%s: %s", err.reason, err.message)); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, r.UpdateJobStatusInApiServer(ascendjob, &ascendjob.Status)
	}

	if ascendjob.GetDeletionTimestamp() != nil {
		hwlog.RunLog.Infof("reconcile cancelled，job<%s> has been deleted", req.NamespacedName)
		r.cleanupJobCache(ascendjob.UID, req.NamespacedName.String())
		return ctrl.Result{}, nil
	}

	// Set default priorities to ascendJob
	r.Scheme.Default(ascendjob)

	// Use common to reconcile the job related pod and service
	err := r.ReconcileJobs(ascendjob, ascendjob.Spec.ReplicaSpecs, ascendjob.Status, &ascendjob.Spec.RunPolicy)
	if err != nil {
		if k8serr.IsConflict(err) {
			return ctrl.Result{Requeue: true}, nil
		}
		hwlog.RunLog.Warnf("Reconcile Job<%s> failed err: %s", req.NamespacedName, err)
		return ctrl.Result{}, err
	}
	if requeueAfter := r.getAndCleanRequeueAfter(ascendjob, req); requeueAfter > 0 {
		return ctrl.Result{RequeueAfter: requeueAfter}, nil
	}
	return ctrl.Result{}, nil
}

func (r *ASJobReconciler) getAndCleanRequeueAfter(ascendjob *mindxdlv1.AscendJob, req ctrl.Request) time.Duration {
	jobKey, err := common.KeyFunc(ascendjob)
	if err != nil {
		hwlog.RunLog.Errorf("couldn't get key for job<%s/%s> object: %v", ascendjob.GetNamespace(),
			ascendjob.GetName(), err)
		return 0
	}
	value, ok := r.ttlRequeues.LoadAndDelete(jobKey)
	if !ok {
		return 0
	}
	requeueAfter, ok := value.(time.Duration)
	if !ok {
		hwlog.RunLog.Errorf("Job<%s> ttlRequeues holds unexpected type %T, ignore it", req.NamespacedName, value)
		return 0
	}
	if requeueAfter > 0 {
		hwlog.RunLog.Infof("Job<%s> TTL requeue after %v", req.NamespacedName, requeueAfter)
		return requeueAfter
	}
	return 0
}

// StartTTLCleanupScanner periodically scans all finished AscendJobs and deletes
// those whose TTLSecondsAfterFinished has expired.
func (r *ASJobReconciler) StartTTLCleanupScanner(ctx context.Context) error {
	wait.UntilWithContext(ctx, func(ctx context.Context) {
		r.scanExpiredTTLJobs(ctx)
	}, time.Duration(r.jobScanInterval)*time.Second)
	return nil
}

func (r *ASJobReconciler) scanExpiredTTLJobs(ctx context.Context) {
	jobList := &mindxdlv1.AscendJobList{}
	if err := r.List(ctx, jobList); err != nil {
		hwlog.RunLog.Warnf("failed to list AscendJobs in TTL scanner: %v", err)
		return
	}

	for i := range jobList.Items {
		job := &jobList.Items[i]
		hwlog.RunLog.Debugf("start to scan expired TTL jobs, job: %s/%s", job.Namespace, job.Name)
		if !util.IsSucceeded(job.Status) && !util.IsFailed(job.Status) {
			continue
		}
		expireTime, ok := ttlExpireTime(&job.Spec.RunPolicy, &job.Status)
		if !ok || time.Now().Before(expireTime) {
			hwlog.RunLog.Debugf("Job %s/%s TTL expires in %v", job.Namespace, job.Name, time.Until(expireTime))
			continue
		}
		if err := r.Delete(ctx, job); err != nil {
			hwlog.RunLog.Warnf("TTL scanner failed to delete expired job<%s/%s>: %v", job.Namespace, job.Name, err)
			continue
		}
		hwlog.RunLog.Infof("Job %s/%s TTL expired, deleting job", job.Namespace, job.Name)
	}
}

func (r *ASJobReconciler) isJobDecorator(ctx context.Context, req ctrl.Request) bool {
	// try fetch crds
	resourceTypes := []client.Object{
		&appv1.Deployment{},
		&appv1.StatefulSet{},
		&v1alpha1.Job{},
	}

	for _, obj := range resourceTypes {
		if err := r.Get(ctx, req.NamespacedName, obj); err == nil {
			r.ranktablePipeline(obj)
			return true
		}
	}
	return false
}

func (r *ASJobReconciler) ranktablePipeline(obj metav1.Object) {
	ascendJob, err := ranktable.GetAscendJobFromObject(obj)
	if err != nil {
		hwlog.RunLog.Errorf("extract config failed: %v", err)
		return
	}

	if getJobRequiredNpu(ascendJob) == 0 {
		hwlog.RunLog.Debugf("job <%s> does not require NPU, skip ranktable generation", ascendJob.Name)
		return
	}
	ji, err := r.newJobInfo(ascendJob, ascendJob.Spec.ReplicaSpecs, &ascendJob.Status, &ascendJob.Spec.RunPolicy)
	if err != nil {
		hwlog.RunLog.Errorf("failed to generate ranktable for job<%s>, err: %v", ascendJob.Name, err)
		return
	}
	r.genRankTable(ji)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ASJobReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if r == nil {
		return errors.New("nil pointer")
	}

	c, err := controller.New(r.ControllerName(), mgr, controller.Options{
		Reconciler: r,
		RateLimiter: workqueue.NewMaxOfRateLimiter(
			workqueue.NewItemExponentialFailureRateLimiter(workQueueBaseDelay, workQueueMaxDelay),
			&workqueue.BucketRateLimiter{Limiter: rate.NewLimiter(rate.Limit(workQueueQps), workQueueBurst)},
		),
	})
	if err != nil {
		return err
	}

	if err := mgr.Add(manager.RunnableFunc(r.StartTTLCleanupScanner)); err != nil {
		return err
	}

	return r.watchRelatedResource(c, mgr)
}

type resourceOption struct {
	kind          source.Source
	predicateFunc predicate.Funcs
}

func (r *ASJobReconciler) watchRelatedResource(c controller.Controller, mgr ctrl.Manager) error {
	if err := r.watchAscendJobRelatedResource(c, mgr); err != nil {
		return err
	}
	if err := r.watchVolcanoJobRelatedResource(c, mgr); err != nil {
		return err
	}
	if err := r.watchDeploymentRelatedResource(c, mgr); err != nil {
		return err
	}
	return r.watchStatefulSetRelatedResource(c, mgr)
}

func (r *ASJobReconciler) watchAscendJobRelatedResource(c controller.Controller, mgr ctrl.Manager) error {
	cache := mgr.GetCache()
	if err := c.Watch(source.Kind(cache, &mindxdlv1.AscendJob{}), &handler.EnqueueRequestForObject{},
		predicate.Funcs{CreateFunc: r.onOwnerCreateFunc(), DeleteFunc: r.onOwnerDeleteFunc()},
	); err != nil {
		return err
	}
	resourceOptions := []*resourceOption{
		{kind: source.Kind(cache, &corev1.Pod{}),
			predicateFunc: predicate.Funcs{DeleteFunc: r.onPodDeleteFunc(), UpdateFunc: r.onPodUpdateFunc()}},
		{kind: source.Kind(cache, &corev1.Service{})},
	}

	if r.Config.EnableGangScheduling {
		_, mapErr := mgr.GetRESTMapper().RESTMapping(schema.GroupKind{
			Group: v1beta1.SchemeGroupVersion.Group,
			Kind:  "PodGroup"}, v1beta1.SchemeGroupVersion.Version)

		if mapErr != nil {
			hwlog.RunLog.Errorf("enableGangScheduling is true, but PodGroup is not in cluster")
			return mapErr
		}
		resourceOptions = append(resourceOptions, &resourceOption{
			kind: source.Kind(cache, &v1beta1.PodGroup{})})
	}

	for _, src := range resourceOptions {
		if err := c.Watch(src.kind, handler.EnqueueRequestForOwner(mgr.GetScheme(), mgr.GetRESTMapper(),
			&mindxdlv1.AscendJob{}, handler.OnlyControllerOwner()), src.predicateFunc); err != nil {
			return err
		}
	}
	return nil
}

func (r *ASJobReconciler) watchVolcanoJobRelatedResource(c controller.Controller, mgr ctrl.Manager) error {
	cache := mgr.GetCache()
	if err := c.Watch(source.Kind(cache, &v1alpha1.Job{}), &handler.EnqueueRequestForObject{},
		predicate.Funcs{CreateFunc: r.onOwnerCreateFunc(), DeleteFunc: r.onOwnerDeleteFunc()},
	); err != nil {
		return err
	}
	return c.Watch(source.Kind(cache, &corev1.Pod{}), handler.EnqueueRequestForOwner(mgr.GetScheme(),
		mgr.GetRESTMapper(), &v1alpha1.Job{}, handler.OnlyControllerOwner()))
}

func (r *ASJobReconciler) watchDeploymentRelatedResource(c controller.Controller, mgr ctrl.Manager) error {
	cache := mgr.GetCache()
	if err := c.Watch(source.Kind(cache, &appv1.Deployment{}), &handler.EnqueueRequestForObject{},
		predicate.Funcs{CreateFunc: r.onOwnerCreateFunc(), DeleteFunc: r.onOwnerDeleteFunc()},
	); err != nil {
		return err
	}
	return c.Watch(source.Kind(cache, &corev1.Pod{}),
		handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, object client.Object) []reconcile.Request {
			deployPod := false
			for _, owner := range object.GetOwnerReferences() {
				if owner.Controller != nil && *owner.Controller && owner.Kind == "ReplicaSet" {
					deployPod = true
					break
				}
			}
			if !deployPod {
				return nil
			}
			return []reconcile.Request{
				{NamespacedName: types.NamespacedName{
					Name:      object.GetLabels()[deployLabelKey],
					Namespace: object.GetNamespace(),
				}},
			}
		}),
	)
}

func (r *ASJobReconciler) watchStatefulSetRelatedResource(c controller.Controller, mgr ctrl.Manager) error {
	cache := mgr.GetCache()
	if err := c.Watch(source.Kind(cache, &appv1.StatefulSet{}), &handler.EnqueueRequestForObject{},
		predicate.Funcs{CreateFunc: r.onOwnerCreateFunc(), DeleteFunc: r.onOwnerDeleteFunc()},
	); err != nil {
		return err
	}
	return c.Watch(source.Kind(cache, &corev1.Pod{}), handler.EnqueueRequestForOwner(mgr.GetScheme(),
		mgr.GetRESTMapper(), &appv1.StatefulSet{}, handler.OnlyControllerOwner()))
}

func (r *ASJobReconciler) onOwnerCreateFunc() func(event.CreateEvent) bool {
	return func(e event.CreateEvent) bool {
		plugin := ranktable.FindPluginForObject(e.Object)
		if plugin == nil {
			return r.ascendJobCreateFunc(e)
		}
		if !plugin.ShouldGenerateRankTable(e.Object) {
			return false
		}

		ascendJob, err := plugin.ExtractObjToAscendJob(e.Object)
		if err != nil {
			hwlog.RunLog.Errorf("extract config failed: %v", err)
			return false
		}

		r.setRankTableGenerator(e.Object.GetUID(), ranktable.NewGenerator(ascendJob))
		hwlog.RunLog.Infof("create rtGenerator for %s %s", ascendJob.TypeMeta.Kind, ascendJob.Name)
		return true
	}
}

func (r *ASJobReconciler) ascendJobCreateFunc(e event.CreateEvent) bool {
	ascendJob, ok := e.Object.(*mindxdlv1.AscendJob)
	if !ok {
		return true
	}
	msg := fmt.Sprintf("Job %s is create.", e.Object.GetName())
	hwlog.RunLog.Info(msg)
	err := util.UpdateJobConditions(&ascendJob.Status, commonv1.JobCreated, "JobCreated", msg)
	if err != nil {
		hwlog.RunLog.Errorf("Job<%s/%s> append job condition error: %v", ascendJob.Namespace, ascendJob.Name, err)
		return false
	}
	r.setVersion(ascendJob.UID, defaultPodVersion)
	r.setBackoffLimit(ascendJob.UID, unsetBackoffLimits)
	if ascendJob.Spec.RunPolicy.BackoffLimit != nil {
		r.setBackoffLimit(ascendJob.UID, *ascendJob.Spec.RunPolicy.BackoffLimit)
	} else if err = r.setFaultRetryTimesToBackoffLimits(ascendJob); err != nil {
		hwlog.RunLog.Errorf("failed to get fault-retry-times, error: %v", err)
		return false
	}
	if frame, err := mindxdlv1.GetJobFramework(ascendJob); err == nil {
		r.setRankTableGenerator(ascendJob.UID, ranktable.NewGenerator(ascendJob))
		hwlog.RunLog.Infof("create rtGenerator for frame %s Job %s", frame, ascendJob.Name)
	}
	return true
}

// setFaultRetryTimesToBackoffLimits assigns the value of fault-retry-times to backoffLimits.
func (r *ASJobReconciler) setFaultRetryTimesToBackoffLimits(ascendJob *mindxdlv1.AscendJob) error {
	if len(ascendJob.ObjectMeta.Labels) == 0 {
		return nil
	}
	if value, ok := ascendJob.ObjectMeta.Labels[labelFaultRetryTimes]; ok && value != "" {
		faultRetryTimes, err := strconv.Atoi(value)
		if err != nil {
			hwlog.RunLog.Errorf("failed to convert string to int, error: %v", err)
			return err
		}
		r.setBackoffLimit(ascendJob.UID, int32(faultRetryTimes))
	}
	return nil
}

func (r *ASJobReconciler) onOwnerDeleteFunc() func(deleteEvent event.DeleteEvent) bool {
	return func(e event.DeleteEvent) bool {
		ascendJob, ok := e.Object.(*mindxdlv1.AscendJob)
		if !ok {
			r.removeRankTableGenerator(e.Object.GetUID())
			return false
		}
		msg := fmt.Sprintf("Job %s is deleted.", e.Object.GetName())
		hwlog.RunLog.Info(msg)
		r.cleanupJobCache(ascendJob.UID, ascendJob.Namespace+"/"+ascendJob.Name)
		return true
	}
}

// onPodDeleteFunc does some necessary processing logic when a pod is deleted.
func (r *ASJobReconciler) onPodDeleteFunc() func(event.DeleteEvent) bool {
	return func(e event.DeleteEvent) bool {
		controllerRef := metav1.GetControllerOf(e.Object)
		replicaType, ok := e.Object.GetLabels()[commonv1.ReplicaTypeLabel]
		if !ok || len(replicaType) == 0 {
			return false
		}
		version, ok := e.Object.GetLabels()[podVersionLabel]
		if !ok || len(version) == 0 {
			return false
		}
		versionNumber, err := strconv.Atoi(version)
		if err != nil {
			hwlog.RunLog.Errorf("failed to convert string to int, err: %v", err)
			return false
		}
		hwlog.RunLog.Infof("deleted pod <%s> version is: %v", e.Object.GetName(), version)
		if controllerRef == nil {
			return true
		}
		currentVersion, ok := r.getVersion(controllerRef.UID)
		if ok && int32(versionNumber) == currentVersion {
			r.setVersion(controllerRef.UID, currentVersion+1)
		}
		r.handleHotswitchPodDelete(e)
		return true
	}
}

func (r *ASJobReconciler) handleHotswitchPodDelete(e event.DeleteEvent) {
	pod, ok := e.Object.(*corev1.Pod)
	if !ok {
		return
	}
	if pod.Annotations[api.PodTypeKey] == api.PodTypeBackup {
		handleNewPodDeleted(pod, r)
	} else if pod.Annotations[api.InHotSwitchFlowKey] == api.InHotSwitchFlowValue {
		handleOldPodDeleted(pod, r)
	}
}

// hotswitchJobKey returns the job (namespace/name) which the hot-switch pod belongs to.
func hotswitchJobKey(pod *v1.Pod) string {
	if jobName := pod.Labels[commonv1.JobNameLabel]; jobName != "" {
		return fmt.Sprintf("%s/%s", pod.Namespace, jobName)
	}
	return fmt.Sprintf("%s/%s", pod.Namespace, getJobKeyByPod(pod))
}

func handleOldPodDeleted(pod *v1.Pod, r *ASJobReconciler) {
	if r == nil {
		hwlog.RunLog.Errorf("hotswitch: reconciler is nil")
		return
	}
	start := time.Now()
	jobKey, traceID := hotswitchJobKey(pod), pod.Annotations[api.BackupNewPodNameKey]
	hwlog.RunLog.Infof("hotswitch: job<%s> traceID<%s> old pod<%s/%s> deleted", jobKey, traceID, pod.Namespace, pod.Name)
	ctx := context.TODO()
	newPod := &v1.Pod{}
	if err := r.Get(ctx, types.NamespacedName{Namespace: pod.Namespace, Name: traceID}, newPod); err != nil {
		hwlog.RunLog.Errorf("hotswitch: job<%s> traceID<%s> could not find new pod<%s/%s>, err: %v",
			jobKey, traceID, pod.Namespace, traceID, err)
		return
	}
	original := newPod.DeepCopy()
	delete(newPod.Annotations, api.PodTypeKey)
	delete(newPod.Annotations, api.BackupSourcePodNameKey)
	patch := client.MergeFrom(original)
	err := r.Patch(context.TODO(), newPod, patch)
	if err != nil {
		hwlog.RunLog.Errorf("hotswitch: job<%s> traceID<%s> delete annotations[podType、backupSourcePodName] failed, pod: %s/%s,err:%v",
			jobKey, traceID, newPod.Namespace, newPod.Name, err)
		return
	}
	hwlog.RunLog.Infof("hotswitch: job<%s> traceID<%s> delete annotations[podType、backupSourcePodName] success, pod: %s/%s, cost: %v",
		jobKey, traceID, newPod.Namespace, newPod.Name, time.Since(start))

	// genn ranktable again in hotswitch scene
	jobId := getJobKeyByPod(pod)
	rtg, ok := r.getRankTableGenerator(jobId)
	if !ok {
		hwlog.RunLog.Warnf("rank table generator not found for job %s", jobId)
		return
	}
	rtg.SetStatus(utils.InitialRTStatus)
	rtg.SetFileStatus(utils.InitialRTStatus)
	rtg.SetConfigmapStatus(utils.InitialRTStatus)
	hwlog.RunLog.Infof("hotswitch: job<%s> traceID<%s> ranktable status reset, total cost: %v",
		jobKey, traceID, time.Since(start))
}

func handleNewPodDeleted(pod *v1.Pod, r *ASJobReconciler) {
	if r == nil {
		hwlog.RunLog.Errorf("hotswitch: reconciler is nil")
		return
	}
	start := time.Now()
	jobKey, oldPodName := hotswitchJobKey(pod), pod.Annotations[api.BackupSourcePodNameKey]
	hwlog.RunLog.Infof("hotswitch: job<%s> traceID<%s> new pod<%s/%s> deleted", jobKey, pod.Name, pod.Namespace, pod.Name)
	ctx := context.TODO()
	oldPod := &v1.Pod{}
	if err := r.Get(ctx, types.NamespacedName{Namespace: pod.Namespace, Name: oldPodName}, oldPod); err != nil {
		hwlog.RunLog.Errorf("hotswitch: job<%s> traceID<%s> get old pod<%s/%s> err: %v",
			jobKey, pod.Name, pod.Namespace, oldPodName, err)
		return
	}
	original := oldPod.DeepCopy()
	delete(oldPod.Annotations, api.InHotSwitchFlowKey)
	delete(oldPod.Annotations, api.BackupNewPodNameKey)
	patch := client.MergeFrom(original)
	err := r.Patch(context.TODO(), oldPod, patch)
	if err != nil {
		hwlog.RunLog.Errorf("hotswitch: job<%s> traceID<%s> delete annotations[inHotSwitchFlow、backupNewPodName] failed, pod: %s/%s,err:%v",
			jobKey, pod.Name, oldPod.Namespace, oldPod.Name, err)
		return
	}
	hwlog.RunLog.Infof("hotswitch: job<%s> traceID<%s> delete annotations[inHotSwitchFlow、backupNewPodName] success, pod: %s/%s, cost: %v",
		jobKey, pod.Name, oldPod.Namespace, oldPod.Name, time.Since(start))
}

// ControllerName get controller name
func (r *ASJobReconciler) ControllerName() string {
	return api.ControllerName
}

// GetAPIGroupVersionKind get api group version kind
func (r *ASJobReconciler) GetAPIGroupVersionKind() schema.GroupVersionKind {
	return mindxdlv1.GroupVersion.WithKind(api.AscendJobKind)
}

// GetAPIGroupVersion get api group version
func (r *ASJobReconciler) GetAPIGroupVersion() schema.GroupVersion {
	return mindxdlv1.GroupVersion
}

// GetGroupNameLabelValue get group name label value
func (r *ASJobReconciler) GetGroupNameLabelValue() string {
	return mindxdlv1.GroupVersion.Group
}

// GetJobFromInformerCache get job from informer cache
func (r *ASJobReconciler) GetJobFromInformerCache(namespace, name string) (metav1.Object, error) {
	ascendjob := &mindxdlv1.AscendJob{}
	err := r.Get(context.Background(), types.NamespacedName{
		Namespace: namespace, Name: name,
	}, ascendjob)
	return ascendjob, err
}

// GetJobFromAPIClient get job from api server
func (r *ASJobReconciler) GetJobFromAPIClient(namespace, name string) (metav1.Object, error) {
	job := &mindxdlv1.AscendJob{}

	err := r.apiReader.Get(context.Background(), types.NamespacedName{Namespace: namespace, Name: name}, job)
	if err != nil {
		if k8serr.IsNotFound(err) {
			hwlog.RunLog.Warnf("Job<%s/%s> not found, err: %s", namespace, name, err)
		} else {
			hwlog.RunLog.Errorf("failed to get Job<%s/%s> from api-server. err: %s", namespace, name, err)
		}
		return nil, err
	}
	return job, nil
}

// DeleteJob deletes the job.
func (r *ASJobReconciler) DeleteJob(job interface{}) error {
	ascendjob, ok := job.(*mindxdlv1.AscendJob)
	if !ok {
		return fmt.Errorf("%v is not a type of Job", ascendjob)
	}

	if err := r.Delete(context.Background(), ascendjob); err != nil {
		r.recorder.Eventf(ascendjob, v1.EventTypeWarning, FailedDeleteJobReason, "Error deleting: %v", err)
		hwlog.RunLog.Errorf("failed to delete job<%s-%s>, err: %s", ascendjob.Namespace, ascendjob.Name, err)
		return err
	}

	r.recorder.Eventf(ascendjob, v1.EventTypeNormal, SuccessfulDeleteJobReason, "Deleted job: %v", ascendjob.Name)
	hwlog.RunLog.Infof("job<%s-%s> has been deleted", ascendjob.Namespace, ascendjob.Name)
	return nil
}

// UpdateJobStatusInApiServer update job status in api-server.
func (r *ASJobReconciler) UpdateJobStatusInApiServer(job interface{}, jobStatus *commonv1.JobStatus) error {
	if jobStatus.ReplicaStatuses == nil {
		jobStatus.ReplicaStatuses = map[commonv1.ReplicaType]*commonv1.ReplicaStatus{}
	}
	ascendjob, ok := job.(*mindxdlv1.AscendJob)
	if !ok {
		return fmt.Errorf("%v is not a type of Job", ascendjob)
	}
	startTime := time.Now()
	defer func() {
		hwlog.RunLog.Infof("Finished updating Job Status %q (%v)",
			ascendjob.Name, time.Since(startTime))
	}()

	ascendjob = ascendjob.DeepCopy()
	ascendjob.Status = *jobStatus.DeepCopy()

	return r.Status().Update(context.Background(), ascendjob)
}

// SetClusterSpec Set Envs for AscendJob
func (r *ASJobReconciler) SetClusterSpec(job interface{}, podTemplate *corev1.PodTemplateSpec,
	rtype, index string) error {
	return nil
}

// GetDefaultContainerName Get default container name
func (r *ASJobReconciler) GetDefaultContainerName() string {
	return api.DefaultContainerName
}

// GetDefaultContainerPortName get default container port name
func (r *ASJobReconciler) GetDefaultContainerPortName() string {
	return api.DefaultPortName
}

// IsMasterRole check whether the role is master
func (r *ASJobReconciler) IsMasterRole(_ map[commonv1.ReplicaType]*commonv1.ReplicaSpec,
	rtype commonv1.ReplicaType, _ int) bool {
	return rtype == mindxdlv1.MindSporeReplicaTypeScheduler ||
		rtype == mindxdlv1.PytorchReplicaTypeMaster
}

func (r *ASJobReconciler) writeRanktableToCm(jobName, namespace string, uid types.UID) error {
	configmapName := configmapPrefix + jobName
	cm := &corev1.ConfigMap{}
	namespacedname := types.NamespacedName{Namespace: namespace, Name: configmapName}
	err := r.Get(context.TODO(), namespacedname, cm)
	if err != nil {
		return err
	}
	rtg, ok := r.getRankTableGenerator(uid)
	if !ok {
		return fmt.Errorf("ranktable generaotor not found for job %s", jobName)
	}
	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}
	cm.Data[configmapKey], err = rtg.ToString()
	if err != nil {
		return err
	}
	// The timestamp is initialized to 0 when ascend operator startup, rather than current time.
	// The purpose is to prevent timestamp continuously increasing when ascend operator restarts multiple times,
	// which could lead to tasks mistakenly believing that rank table has been updated.
	cm.Data[configmapVersion] = strconv.FormatUint(rtg.GetTimeStamp(), decimal)
	if err := r.Update(context.TODO(), cm); err != nil {
		return err
	}
	return nil
}

func (r *ASJobReconciler) onPodUpdateFunc() func(event.UpdateEvent) bool {
	return func(e event.UpdateEvent) bool {
		oldPod, oldPodOk := e.ObjectOld.(*corev1.Pod)
		if !oldPodOk {
			hwlog.RunLog.Errorf("objectOld unable to convert object to Pod:%v", e.ObjectOld)
			return false
		}
		newPod, newPodOk := e.ObjectNew.(*corev1.Pod)
		if !newPodOk {
			hwlog.RunLog.Errorf("objectNew unable to convert object to Pod:%v", e.ObjectNew)
			return false
		}
		if newPod.Annotations[api.NeedVolcanoOpeKey] == api.OpeTypeDelete {
			// when add needVolcanoOpe[delete],wait for volcano to delete pod
			return false
		}
		if newPod.Annotations[api.NeedOperatorOpeKey] == api.OpeTypeCreate &&
			oldPod.Annotations[api.NeedOperatorOpeKey] != api.OpeTypeCreate {
			hwlog.RunLog.Infof("detected needOperatorOpe[create],will create backup pod based on pod %v", newPod.Name)
		}
		if newPod.Annotations[api.NeedOperatorOpeKey] == api.OpeTypeDelete {
			hwlog.RunLog.Infof("detected needOperatorOpe[delete],will delete pod %v", newPod.Name)
			r.deletePod(newPod)
		}
		return true
	}
}

func (r *ASJobReconciler) deletePod(pod *corev1.Pod) {
	const timeout = 30 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	deletePolicy := metav1.DeletePropagationBackground
	gracePeriod := int64(0) // force kill pod
	deleteOptions := &client.DeleteOptions{
		PropagationPolicy:  &deletePolicy,
		GracePeriodSeconds: &gracePeriod,
	}

	if err := r.Delete(ctx, pod, deleteOptions); err != nil {
		if !k8serr.IsNotFound(err) {
			hwlog.RunLog.Errorf("failed to force delete pod %s/%s: %v", pod.Namespace, pod.Name, err)
		} else {
			hwlog.RunLog.Infof("pod %s/%s not found, might be already deleted", pod.Namespace, pod.Name)
		}
		return
	}
	hwlog.RunLog.Infof("successfully force deleted pod %s/%s", pod.Namespace, pod.Name)

}

// getJobKeyByPod get job unique key by pod
func getJobKeyByPod(info *v1.Pod) types.UID {
	if info == nil {
		hwlog.RunLog.Errorf("serious error, get unique key failed, pod is nil")
		return ""
	}
	for _, owner := range info.GetOwnerReferences() {
		if owner.Controller != nil && *owner.Controller {
			return owner.UID
		}
	}
	hwlog.RunLog.Error("serious error, get unique key failed, pod don't have controller")
	return ""
}
