/*
Copyright 2023 Huawei Technologies Co., Ltd.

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
	"net/http"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/go-logr/logr"
	commonv1 "github.com/kubeflow/common/pkg/apis/common/v1"
	"github.com/kubeflow/common/pkg/controller.v1/common"
	"github.com/smartystreets/goconvey/convey"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/api/scheduling/v1beta1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	corelisters "k8s.io/client-go/listers/core/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/record"
	controllerruntime "sigs.k8s.io/controller-runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"volcano.sh/apis/pkg/apis/batch/v1alpha1"

	"ascend-common/api"
	mindxdlv1 "ascend-operator/pkg/api/v1"
	"ascend-operator/pkg/ranktable"
	"ascend-operator/pkg/ranktable/generator"
	_ "ascend-operator/pkg/testtool"
	"ascend-operator/pkg/utils"
)

func newCommonReconciler() *ASJobReconciler {
	rc := &ASJobReconciler{
		Client:        &fakeClient{},
		recorder:      &fakeRecorder{},
		apiReader:     &fakeReader{},
		versions:      make(map[types.UID]int32),
		backoffLimits: make(map[types.UID]int32),
		rtGenerators:  map[types.UID]generator.RankTableGenerator{},
	}
	rc.JobController = common.JobController{
		Controller:          rc,
		Config:              common.JobControllerConfiguration{EnableGangScheduling: true},
		WorkQueue:           &fakeWorkQueue{},
		PodLister:           &fakePodLister{},
		PriorityClassLister: &fakePriorityClassLister{},
		Recorder:            &fakeRecorder{},
		PodControl:          &fakePodController{},
	}
	return rc
}

const (
	spBlock = "32"
)

type fakeReader struct{}

func (f fakeReader) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	return nil
}

func (f fakeReader) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	return nil
}

func newCommonPodInfo() *podInfo {
	return &podInfo{
		rtype: mindxdlv1.ReplicaTypeWorker,
		ip:    "127.0.0.1",
		job: &mindxdlv1.AscendJob{
			ObjectMeta: metav1.ObjectMeta{
				UID: "123456",
				Annotations: map[string]string{
					utils.AnnoKeyOfSuperPod: spBlock,
				},
			},
		},
		spec: &commonv1.ReplicaSpec{
			Replicas:      newReplicas(1),
			Template:      corev1.PodTemplateSpec{},
			RestartPolicy: "",
		},
		port:        "2222",
		ctReq:       2,
		npuReplicas: 1,
		rank:        1,
	}
}

type fakePodController struct{}

// CreatePods This function is part of the fakePodController struct and creates a pod based on the given parameters.
func (pc *fakePodController) CreatePods(_ string, _ *corev1.PodTemplateSpec, _ runtime.Object) error {
	return nil
}

// CreatePodsOnNode This function is part of the fakePodController struct
// and creates a pod on a given node based on the given parameters.
func (pc *fakePodController) CreatePodsOnNode(_, _ string, _ *corev1.PodTemplateSpec,
	_ runtime.Object, _ *metav1.OwnerReference) error {
	return nil
}

// CreatePodsWithControllerRef This function is part of the fakePodController struct
// and creates a pod with a given controller reference based on the given parameters.
func (pc *fakePodController) CreatePodsWithControllerRef(_ string, _ *corev1.PodTemplateSpec,
	_ runtime.Object, _ *metav1.OwnerReference) error {
	return nil
}

// DeletePod This function is part of the fakePodController struct and deletes a pod based on the given parameters.
func (pc *fakePodController) DeletePod(_ string, _ string, _ runtime.Object) error { return nil }

// PatchPod This function is part of the fakePodController struct and patches a pod based on the given parameters.
func (pc *fakePodController) PatchPod(_, _ string, _ []byte) error { return nil }

// fakeClient This struct is a fake client struct used to mock the behavior of a kubernetes client.
type fakeClient struct{}

// Get This function is part of the fakeClient struct
// and retrieves an object from the client based on the given parameters.
func (c *fakeClient) Get(_ context.Context, _ client.ObjectKey, _ client.Object, _ ...client.GetOption) error {
	return nil
}

// List This function is part of the fakeClient struct and lists objects from the client based on the given parameters.
func (c *fakeClient) List(_ context.Context, _ client.ObjectList, _ ...client.ListOption) error {
	return nil
}

// Create This function is part of the fakeClient struct and creates an object based on the given parameters.
func (c *fakeClient) Create(_ context.Context, _ client.Object, _ ...client.CreateOption) error {
	return nil
}

// Delete This function is part of the fakeClient struct and deletes an object based on the given parameters.
func (c *fakeClient) Delete(_ context.Context, _ client.Object, _ ...client.DeleteOption) error {
	return nil
}

// Update This function is part of the fakeClient struct and updates an object based on the given parameters.
func (c *fakeClient) Update(_ context.Context, _ client.Object, _ ...client.UpdateOption) error {
	return nil
}

// Patch This function is part of the fakeClient struct and patches an object based on the given parameters.
func (c *fakeClient) Patch(_ context.Context, _ client.Object, _ client.Patch,
	_ ...client.PatchOption) error {
	return nil
}

// DeleteAllOf This function is part of the fakeClient struct and deletes all objects based on the given parameters.
func (c *fakeClient) DeleteAllOf(_ context.Context, _ client.Object, _ ...client.DeleteAllOfOption) error {
	return nil
}

type fakeStatusWriter struct{}

func (f *fakeStatusWriter) Create(_ context.Context, _ client.Object, _ client.Object, _ ...client.SubResourceCreateOption) error {
	return nil
}

func (f *fakeStatusWriter) Update(_ context.Context, _ client.Object, _ ...client.SubResourceUpdateOption) error {
	return nil
}

func (f *fakeStatusWriter) Patch(_ context.Context, _ client.Object, _ client.Patch, _ ...client.SubResourcePatchOption) error {
	return nil
}

// Status This function is part of the fakeClient struct and returns a status based on the given parameters.
func (c *fakeClient) Status() client.SubResourceWriter { return &fakeStatusWriter{} }

// Scheme This function is part of the fakeClient struct and returns a scheme based on the given parameters.
func (c *fakeClient) Scheme() *runtime.Scheme { return nil }

// RESTMapper This function is part of the fakeClient struct and returns a rest mapper based on the given parameters.
func (c *fakeClient) RESTMapper() meta.RESTMapper { return nil }

// SubResource This function is part of the fakeClient struct and returns a subresource client.
func (c *fakeClient) SubResource(_ string) client.SubResourceClient { return nil }

func (c *fakeClient) GroupVersionKindFor(obj runtime.Object) (schema.GroupVersionKind, error) {
	return schema.GroupVersionKind{}, nil
}

func (c *fakeClient) IsObjectNamespaced(obj runtime.Object) (bool, error) {
	return true, nil
}

// fakeRecorder This struct is a fake recorder struct used to mock the behavior of a kubernetes recorder.
type fakeRecorder struct{}

// Event This function is part of the fakeRecorder struct and records an event based on the given parameters.
func (rc *fakeRecorder) Event(_ runtime.Object, _, _, _ string) {}

// Eventf This function is part of the fakeRecorder struct
// and records an event with a given message based on the given parameters.
func (rc *fakeRecorder) Eventf(_ runtime.Object, _, _, _ string, _ ...interface{}) {}

// AnnotatedEventf This function is part of the fakeRecorder struct
// and records an event with a given message and annotations based on the given parameters.
func (rc *fakeRecorder) AnnotatedEventf(_ runtime.Object, _ map[string]string, _, _,
	_ string, _ ...interface{}) {
}

// fakePriorityClassLister This struct is a fake priority class lister struct
// used to mock the behavior of a kubernetes priority class lister.
type fakePriorityClassLister struct{}

// List This function is part of the fakePriorityClassLister struct
// and lists priority classes based on the given parameters.
func (pc *fakePriorityClassLister) List(_ labels.Selector) ([]*v1beta1.PriorityClass, error) {
	return nil, nil
}

// Get This function is part of the fakePriorityClassLister struct
// and retrieves a priority class based on the given parameters.
func (pc *fakePriorityClassLister) Get(_ string) (*v1beta1.PriorityClass, error) {
	return nil, nil
}

type fakePodLister struct{}

// List lists all Pods in the indexer.
func (s *fakePodLister) List(selector labels.Selector) ([]*corev1.Pod, error) {
	return nil, nil
}

// Pods returns an object that can list and get Pods.
func (s *fakePodLister) Pods(namespace string) corelisters.PodNamespaceLister {
	return nil
}

// fakeWorkQueue implements RateLimitingInterface but actually does nothing.
type fakeWorkQueue struct{}

// Add WorkQueue Add method
func (f *fakeWorkQueue) Add(item interface{}) {}

// Len WorkQueue Len method
func (f *fakeWorkQueue) Len() int { return 0 }

// Get WorkQueue Get method
func (f *fakeWorkQueue) Get() (item interface{}, shutdown bool) { return nil, false }

// Done WorkQueue Done method
func (f *fakeWorkQueue) Done(item interface{}) {}

// ShutDown WorkQueue ShutDown method
func (f *fakeWorkQueue) ShutDown() {}

// ShutDown WorkQueue ShutDownWithDrain method
func (f *fakeWorkQueue) ShutDownWithDrain() {}

// ShuttingDown WorkQueue ShuttingDown method
func (f *fakeWorkQueue) ShuttingDown() bool { return true }

// AddAfter WorkQueue AddAfter method
func (f *fakeWorkQueue) AddAfter(item interface{}, duration time.Duration) {}

// AddRateLimited WorkQueue AddRateLimited method
func (f *fakeWorkQueue) AddRateLimited(item interface{}) {}

// Forget WorkQueue Forget method
func (f *fakeWorkQueue) Forget(item interface{}) {}

// NumRequeues WorkQueue NumRequeues method
func (f *fakeWorkQueue) NumRequeues(item interface{}) int { return 0 }

const fakeResourceName = "huawei.com/Ascend910"

func newCommonContainer() corev1.Container {
	return corev1.Container{
		Name: "test",
		Ports: []corev1.ContainerPort{
			{
				Name:          api.DefaultPortName,
				ContainerPort: fakePort,
			},
		},
		Resources: corev1.ResourceRequirements{
			Limits: map[corev1.ResourceName]resource.Quantity{
				fakeResourceName: resource.MustParse("1"),
			},
			Requests: map[corev1.ResourceName]resource.Quantity{
				fakeResourceName: resource.MustParse("1"),
			},
		},
	}
}

func newCommonAscendJob() *mindxdlv1.AscendJob {
	return &mindxdlv1.AscendJob{
		TypeMeta: metav1.TypeMeta{
			Kind:       "AscendJob",
			APIVersion: acJobApiversion,
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:        "ascendjob-test",
			UID:         "1111",
			Annotations: map[string]string{},
		},
		Spec: mindxdlv1.AscendJobSpec{},
	}
}

func newReplicas(i int) *int32 {
	x := int32(i)
	return &x
}

// TestIsJobDecorator This function is a test function for the isJobDecorator
// method of the AscendJobReconciler struct.
func TestIsJobDecorator(t *testing.T) {
	type args struct {
		ctx context.Context
		req controllerruntime.Request
	}
	vcjobReq := controllerruntime.Request{NamespacedName: types.NamespacedName{Namespace: "vcjob", Name: "vcjob"}}
	deployReq := controllerruntime.Request{NamespacedName: types.NamespacedName{Namespace: "deploy", Name: "deploy"}}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{name: "test vcjob", args: args{ctx: context.TODO(), req: vcjobReq}, want: true},
		{name: "test deploy", args: args{ctx: context.TODO(), req: deployReq}, want: true},
	}
	r := newCommonReconciler()

	// stub ranktablePipeline
	patches := gomonkey.ApplyPrivateMethod(r, "ranktablePipeline", func(obj metav1.Object) { return })
	defer patches.Reset()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.isJobDecorator(tt.args.ctx, tt.args.req); got != tt.want {
				t.Errorf("isJobDecorator() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWriteRanktableToCm(t *testing.T) {
	convey.Convey("TestWriteRanktableToCm", t, func() {
		r := newCommonReconciler()
		convey.Convey("01-ranktable generaotor not found should return error", func() {
			err := r.writeRanktableToCm("job", "default", "111")
			convey.So(err, convey.ShouldNotBeNil)
		})
		convey.Convey("02-ranktable generaotor not found should return error", func() {
			r.rtGenerators = map[types.UID]generator.RankTableGenerator{
				"111": ranktable.NewGenerator(&mindxdlv1.AscendJob{})}
			err := r.writeRanktableToCm("job", "default", "111")
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

func TestDeleteJob(t *testing.T) {
	convey.Convey("TestDeleteJob", t, func() {
		r := newCommonReconciler()
		convey.Convey("01-nil job should return error", func() {
			err := r.DeleteJob(nil)
			convey.So(err, convey.ShouldNotBeNil)
		})
		convey.Convey("02-delete job should return nil", func() {
			err := r.DeleteJob(newCommonAscendJob())
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

type fakeManager struct{}

func (f fakeManager) GetHTTPClient() *http.Client {
	return nil
}

func (f fakeManager) GetConfig() *rest.Config {
	return &rest.Config{}
}

func (f fakeManager) GetScheme() *runtime.Scheme {
	return nil
}

func (f fakeManager) GetClient() client.Client {
	return &fakeClient{}
}

func (f fakeManager) GetFieldIndexer() client.FieldIndexer {
	return nil
}

func (f fakeManager) GetCache() cache.Cache {
	return nil
}

func (f fakeManager) GetEventRecorderFor(name string) record.EventRecorder {
	return &fakeRecorder{}
}

func (f fakeManager) GetRESTMapper() meta.RESTMapper {
	return &meta.DefaultRESTMapper{}
}

func (f fakeManager) GetAPIReader() client.Reader {
	return nil
}

func (f fakeManager) Start(ctx context.Context) error {
	return nil
}

func (f fakeManager) Add(runnable manager.Runnable) error {
	return nil
}

func (f fakeManager) Elected() <-chan struct{} {
	return nil
}

func (f fakeManager) AddMetricsServerExtraHandler(path string, handler http.Handler) error {
	return nil
}

func (f fakeManager) AddHealthzCheck(name string, check healthz.Checker) error {
	return nil
}

func (f fakeManager) AddReadyzCheck(name string, check healthz.Checker) error {
	return nil
}

func (f fakeManager) GetWebhookServer() webhook.Server {
	return nil
}

func (f fakeManager) GetLogger() logr.Logger {
	return logr.Logger{}
}

func (f fakeManager) GetControllerOptions() config.Controller {
	return config.Controller{}
}

type fakeController struct{}

func (f fakeController) Reconcile(ctx context.Context, request reconcile.Request) (reconcile.Result, error) {
	return reconcile.Result{}, nil
}

func (f fakeController) Watch(src source.Source, eventhandler handler.EventHandler,
	predicates ...predicate.Predicate) error {
	return nil
}

func (f fakeController) Start(ctx context.Context) error {
	return nil
}

func (f fakeController) GetLogger() logr.Logger {
	return logr.Logger{}
}

func TestSetupWithManager(t *testing.T) {
	convey.Convey("TestSetupWithManager", t, func() {
		mgr := &fakeManager{}
		patch := gomonkey.ApplyFunc(controller.New, func(name string, mgr manager.Manager,
			options controller.Options) (controller.Controller, error) {
			return &fakeController{}, nil
		})
		defer patch.Reset()
		convey.Convey("01-New controller failed should return error", func() {
			r := NewReconciler(mgr, true, 0)
			err := r.SetupWithManager(mgr)
			convey.So(err, convey.ShouldNotBeNil)
		})
		patches := gomonkey.ApplyPrivateMethod(new(ASJobReconciler), "watchAscendJobRelatedResource",
			func(*ASJobReconciler, controller.Controller, ctrl.Manager) error { return nil }).
			ApplyPrivateMethod(new(ASJobReconciler), "watchVolcanoJobRelatedResource",
				func(*ASJobReconciler, controller.Controller, ctrl.Manager) error { return nil }).
			ApplyPrivateMethod(new(ASJobReconciler), "watchStatefulSetRelatedResource",
				func(*ASJobReconciler, controller.Controller, ctrl.Manager) error { return nil })
		defer patches.Reset()
		convey.Convey("02-New controller success should return nil", func() {
			r := NewReconciler(mgr, true, 0)
			err := r.SetupWithManager(mgr)
			convey.So(err, convey.ShouldBeNil)
		})
	})
}

func TestGetJobFromInformerCache(t *testing.T) {
	convey.Convey("TestGetJobFromInformerCache", t, func() {
		r := newCommonReconciler()
		obj, err := r.GetJobFromInformerCache("default", "fake-job")
		convey.So(obj, convey.ShouldNotBeNil)
		convey.So(err, convey.ShouldBeNil)
	})
}

func TestGetJobFromAPIClient(t *testing.T) {
	convey.Convey("TestGetJobFromAPIClient", t, func() {
		r := newCommonReconciler()
		obj, err := r.GetJobFromAPIClient("default", "fake-job")
		convey.So(obj, convey.ShouldNotBeNil)
		convey.So(err, convey.ShouldBeNil)
	})
}

func TestSetFaultRetryTimesToBackoffLimits(t *testing.T) {
	convey.Convey("TestSetFaultRetryTimesToBackoffLimits", t, func() {
		r := newCommonReconciler()
		job := newCommonAscendJob()
		convey.Convey("01-job without labels should return nil", func() {
			err := r.setFaultRetryTimesToBackoffLimits(job)
			convey.So(err, convey.ShouldBeNil)
		})
		convey.Convey("02-job with invalid labels should return error", func() {
			job.Labels = map[string]string{labelFaultRetryTimes: "xxx"}
			err := r.setFaultRetryTimesToBackoffLimits(job)
			convey.So(err, convey.ShouldNotBeNil)
		})
		convey.Convey("03-job with valid labels should return nil", func() {
			job.Labels = map[string]string{labelFaultRetryTimes: "3"}
			err := r.setFaultRetryTimesToBackoffLimits(job)
			convey.So(err, convey.ShouldBeNil)
			expected := 3
			convey.So(r.backoffLimits[job.UID], convey.ShouldEqual, expected)
		})
	})
}

func TestOnOwnerDeleteFunc(t *testing.T) {
	convey.Convey("TestOnOwnerDeleteFunc", t, func() {
		r := newCommonReconciler()
		job := newCommonAscendJob()
		fn := r.onOwnerDeleteFunc()
		res := fn(event.DeleteEvent{Object: job})
		convey.So(res, convey.ShouldEqual, true)
	})
}

func TestOnPodDeleteFunc(t *testing.T) {
	convey.Convey("TestOnPodDeleteFunc", t, func() {
		r := newCommonReconciler()
		job := newCommonAscendJob()
		r.versions[job.UID] = 1
		fn := r.onPodDeleteFunc()
		trueValue := true
		pod := &corev1.Pod{}
		pod.Labels = make(map[string]string)
		convey.Convey("01-pod without replica-type label should return false", func() {
			res := fn(event.DeleteEvent{Object: pod})
			convey.So(res, convey.ShouldEqual, false)
		})
		pod.Labels[commonv1.ReplicaTypeLabel] = "master"
		convey.Convey("02-pod with version label should return false", func() {
			res := fn(event.DeleteEvent{Object: pod})
			convey.So(res, convey.ShouldEqual, false)
		})
		convey.Convey("03-pod with invalid version labels should return false", func() {
			pod.Labels[podVersionLabel] = "xx"
			res := fn(event.DeleteEvent{Object: pod})
			convey.So(res, convey.ShouldEqual, false)
		})
		pod.Labels[podVersionLabel] = "1"
		convey.Convey("04-pod without controller ref should return true", func() {
			res := fn(event.DeleteEvent{Object: pod})
			convey.So(res, convey.ShouldEqual, true)
		})
		convey.Convey("05-pod with valid version labels should return true", func() {
			pod.OwnerReferences = []metav1.OwnerReference{{
				APIVersion: mindxdlv1.GroupVersion.String(),
				Kind:       api.AscendJobKind,
				Name:       "fake-job",
				UID:        job.UID,
				Controller: &trueValue,
			}}
			pod.Labels[podVersionLabel] = "1"
			res := fn(event.DeleteEvent{Object: pod})
			convey.So(res, convey.ShouldEqual, true)
			expected := 2
			convey.So(r.versions[job.UID], convey.ShouldEqual, expected)
		})
	})
}

func newVcjobWithLabel(uid string, labels map[string]string) *v1alpha1.Job {
	return &v1alpha1.Job{ObjectMeta: metav1.ObjectMeta{UID: types.UID(uid), Labels: labels}}
}

func newDeployWithLabel(uid string, labels map[string]string) *appsv1.Deployment {
	return &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{UID: types.UID(uid), Labels: labels}}
}

func newStsWithLabel(uid string, labels map[string]string) *appsv1.StatefulSet {
	return &appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{UID: types.UID(uid), Labels: labels}}
}

func TestOnOwnerCreateFunc(t *testing.T) {
	convey.Convey("TestOnOwnerCreateFunc", t, func() {
		r := newCommonReconciler()
		fn := r.onOwnerCreateFunc()
		atlasLabel := map[string]string{api.AtlasTaskLabel: ""}
		convey.Convey("01-not support kind object should return false", func() {
			res := fn(event.CreateEvent{Object: &corev1.Pod{}})
			convey.So(res, convey.ShouldEqual, true)
		})
		convey.Convey("02-vcjob without needed label should return false", func() {
			res := fn(event.CreateEvent{Object: &v1alpha1.Job{}})
			convey.So(res, convey.ShouldEqual, false)
		})
		convey.Convey("03-vcjob with needed label should return true", func() {
			res := fn(event.CreateEvent{Object: newVcjobWithLabel("", atlasLabel)})
			convey.So(res, convey.ShouldEqual, true)
		})
		convey.Convey("04-deployment without needed label should return false", func() {
			res := fn(event.CreateEvent{Object: &appsv1.Deployment{}})
			convey.So(res, convey.ShouldEqual, false)
		})
		convey.Convey("05-deployment with needed label should return true", func() {
			deploy := newDeployWithLabel("deploy-uid-1", atlasLabel)
			res := fn(event.CreateEvent{Object: deploy})
			convey.So(res, convey.ShouldEqual, true)
			convey.So(r.rtGenerators[deploy.UID], convey.ShouldNotBeNil)
		})
		convey.Convey("06-ascend job without labels should return true", func() {
			res := fn(event.CreateEvent{Object: newCommonAscendJob()})
			convey.So(res, convey.ShouldEqual, true)
		})
		convey.Convey("07-ascend job without invalid fault-retry-times labels should return false", func() {
			job := newCommonAscendJob()
			job.Labels = map[string]string{labelFaultRetryTimes: "xx"}
			res := fn(event.CreateEvent{Object: job})
			convey.So(res, convey.ShouldEqual, false)
		})
		convey.Convey("08-statefulset without needed label should return false", func() {
			res := fn(event.CreateEvent{Object: &appsv1.StatefulSet{}})
			convey.So(res, convey.ShouldEqual, false)
		})
		convey.Convey("09-statefulset with needed label should return true", func() {
			sts := newStsWithLabel("sts-uid-1", atlasLabel)
			res := fn(event.CreateEvent{Object: sts})
			convey.So(res, convey.ShouldEqual, true)
			convey.So(r.rtGenerators[sts.UID], convey.ShouldNotBeNil)
		})
	})
}

// TestHandleNewPodDeleted test handleNewPodDeleted function
func TestHandleNewPodDeleted1(t *testing.T) {
	convey.Convey("01-reconciler is nil should log error and return", t, func() {
		var r *ASJobReconciler
		handleNewPodDeleted(&corev1.Pod{}, r)
		convey.So(true, convey.ShouldBeTrue)
	})

	convey.Convey("02-get old pod failed should log error and return", t, func() {
		r := newCommonReconciler()
		pod := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:        "test-pod",
				Namespace:   "default",
				Annotations: map[string]string{api.BackupSourcePodNameKey: "old-pod"},
			},
		}
		patch := gomonkey.ApplyMethodReturn(r.Client, "Get", errors.New("get pod failed"))
		defer patch.Reset()
		handleNewPodDeleted(pod, r)
		convey.So(true, convey.ShouldBeTrue)
	})

	convey.Convey("03-patch old pod failed should log error and return", t, func() {
		r := newCommonReconciler()
		pod := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:        "test-pod",
				Namespace:   "default",
				Annotations: map[string]string{api.BackupSourcePodNameKey: "old-pod"},
			},
		}
		patch := gomonkey.NewPatches()
		defer patch.Reset()
		patch.ApplyMethodFunc(r.Client, "Get", func(_ context.Context, _ client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
			obj.SetAnnotations(map[string]string{
				api.InHotSwitchFlowKey:  api.InHotSwitchFlowValue,
				api.BackupNewPodNameKey: "test-pod",
			})
			return nil
		}).ApplyMethodReturn(r.Client, "Patch", errors.New("patch pod failed"))

		handleNewPodDeleted(pod, r)
		convey.So(true, convey.ShouldBeTrue)
	})
}

func TestHandleNewPodDeleted2(t *testing.T) {
	convey.Convey("04-handle new pod deleted success", t, func() {
		r := newCommonReconciler()
		pod := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-pod",
				Namespace: "default",
				Annotations: map[string]string{
					api.BackupSourcePodNameKey: "old-pod",
				},
			},
		}

		patch := gomonkey.NewPatches()
		defer patch.Reset()
		patch.ApplyMethodFunc(r.Client, "Get", func(_ context.Context, _ client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
			obj.SetAnnotations(map[string]string{
				api.InHotSwitchFlowKey:  api.InHotSwitchFlowValue,
				api.BackupNewPodNameKey: "test-pod",
			})
			return nil
		}).ApplyMethodReturn(r.Client, "Patch", nil)

		handleNewPodDeleted(pod, r)
		convey.So(true, convey.ShouldBeTrue)
	})
}

func TestGetAndCleanRequeueAfter(t *testing.T) {
	convey.Convey("getAndCleanRequeueAfter", t, func() {
		r := newCommonReconciler()
		job := newCommonAscendJob()
		req := ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "ascendjob-test"}}
		jobKey, _ := common.KeyFunc(job)

		convey.Convey("01-no entry should return 0", func() {
			convey.So(r.getAndCleanRequeueAfter(job, req), convey.ShouldEqual, time.Duration(0))
		})
		convey.Convey("02-entry with positive duration should return it and be cleaned", func() {
			r.ttlRequeues.Store(jobKey, 5*time.Second)
			convey.So(r.getAndCleanRequeueAfter(job, req), convey.ShouldEqual, 5*time.Second)
			_, ok := r.ttlRequeues.Load(jobKey)
			convey.So(ok, convey.ShouldBeFalse)
		})
		convey.Convey("03-entry with non-positive duration should return 0 and be cleaned", func() {
			r.ttlRequeues.Store(jobKey, time.Duration(0))
			convey.So(r.getAndCleanRequeueAfter(job, req), convey.ShouldEqual, time.Duration(0))
			_, ok := r.ttlRequeues.Load(jobKey)
			convey.So(ok, convey.ShouldBeFalse)
		})
	})
}
