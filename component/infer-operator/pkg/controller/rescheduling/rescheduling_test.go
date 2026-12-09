/* Copyright 2026 Huawei Technologies Co., Ltd.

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

package rescheduling

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/smartystreets/goconvey/convey"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"ascend-common/common-utils/hwlog"
	v1 "infer-operator/pkg/api/v1"
	"infer-operator/pkg/common"
	"infer-operator/pkg/controller/workload"
)

var (
	testScheme = runtime.NewScheme()
)

func init() {
	_ = scheme.AddToScheme(testScheme)
	_ = v1.AddToScheme(testScheme)
	hwlog.InitRunLogger(&hwlog.LogConfig{OnlyToStdout: true}, context.Background())
}

func newFakeClient(objects ...runtime.Object) client.Client {
	return fake.NewClientBuilder().WithScheme(testScheme).WithRuntimeObjects(objects...).Build()
}

func createTestPod(name, namespace string, annotations, labels map[string]string) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Namespace:   namespace,
			Annotations: annotations,
			Labels:      labels,
		},
	}
}

func createTestInstanceSet(name, namespace string, priority *int32) *v1.InstanceSet {
	return &v1.InstanceSet{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels: map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
			},
			UID: types.UID("test-uid-123"),
		},
		Spec: v1.InstanceSetSpec{
			Name:     "test-role",
			Replicas: func() *int32 { i := int32(1); return &i }(),
			Priority: priority,
			WorkloadTypeMeta: v1.WorkloadType{
				Kind:       "Deployment",
				APIVersion: "apps/v1",
			},
		},
	}
}

func createTestDeployment(name, namespace string, annotations map[string]string) *appsv1.Deployment {
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:        name,
			Namespace:   namespace,
			Annotations: annotations,
			Labels: map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			},
		},
	}
}

type mockWorkLoadInterface struct {
	ObjectMeta metav1.ObjectMeta
	replicas   int32
	ready      bool
}

func (m *mockWorkLoadInterface) GetWorkLoadObjMeta() metav1.ObjectMeta {
	return m.ObjectMeta
}

func (m *mockWorkLoadInterface) SetWorkLoadObjMeta(objectMeta metav1.ObjectMeta) {
	m.ObjectMeta = objectMeta
}

func (m *mockWorkLoadInterface) GetWorkLoadReplicas() int32 {
	return m.replicas
}

func (m *mockWorkLoadInterface) IsWorkLoadReady() bool {
	return m.ready
}

type mockWorkLoadHandler struct {
	listWorkLoadError   error
	deleteWorkLoadError error
	updateWorkLoadError error
	workLoadList        []workload.WorkLoadInterface
	returnError         bool
}

func (m *mockWorkLoadHandler) CheckOrCreateWorkLoad(context.Context, *v1.InstanceSet,
	common.InstanceIndexer) error {
	return nil
}

func (m *mockWorkLoadHandler) DeleteExtraWorkLoad(context.Context, common.InstanceIndexer, int) error {
	return nil
}

func (m *mockWorkLoadHandler) GetWorkLoadReadyReplicas(context.Context, common.InstanceIndexer) (int, error) {
	return 1, nil
}

func (m *mockWorkLoadHandler) Validate(runtime.RawExtension) error {
	return nil
}

func (m *mockWorkLoadHandler) GetReplicas(runtime.RawExtension) (int32, error) {
	return 1, nil
}

func (m *mockWorkLoadHandler) GetMinResources(runtime.RawExtension) (*corev1.ResourceList, error) {
	return nil, nil
}

func (m *mockWorkLoadHandler) ListWorkLoad(
	ctx context.Context,
	selectLabels map[string]string,
	namespace string,
	filters ...workload.WorkLoadFilter) ([]workload.WorkLoadInterface, error) {
	if m.listWorkLoadError != nil {
		return nil, m.listWorkLoadError
	}
	return m.workLoadList, nil
}

func (m *mockWorkLoadHandler) DeleteWorkLoad(
	ctx context.Context,
	selectLabels map[string]string,
	namespace string,
	filters ...workload.WorkLoadFilter) error {
	if m.deleteWorkLoadError != nil {
		return m.deleteWorkLoadError
	}
	if m.returnError {
		return fmt.Errorf("delete workload failed")
	}
	return nil
}

func (m *mockWorkLoadHandler) UpdateWorkLoad(
	ctx context.Context,
	selectLabels map[string]string,
	namespace string,
	updater workload.WorkloadUpdater,
	filters ...workload.WorkLoadFilter) error {
	if m.updateWorkLoadError != nil {
		return m.updateWorkLoadError
	}
	if m.returnError {
		return fmt.Errorf("update workload failed")
	}
	return nil
}

func createMockWorkLoadHandler() workload.WorkLoadHandler {
	return &mockWorkLoadHandler{
		returnError:  false,
		workLoadList: []workload.WorkLoadInterface{},
	}
}

func createMockWorkLoadHandlerWithError() workload.WorkLoadHandler {
	return &mockWorkLoadHandler{
		returnError:  true,
		workLoadList: []workload.WorkLoadInterface{},
	}
}

func TestNewRescheduler(t *testing.T) {
	convey.Convey("Test NewRescheduler", t, func() {
		convey.Convey("Should create a new Rescheduler", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

			convey.So(rescheduler, convey.ShouldNotBeNil)
			convey.So(rescheduler.client, convey.ShouldEqual, fakeClient)
			convey.So(rescheduler.faultRetryTimesMap, convey.ShouldNotBeNil)
			convey.So(rescheduler.faultWorkLoadMap, convey.ShouldNotBeNil)
		})
	})
}

func TestRescheduler_SetWorkLoadHandlerFactory(t *testing.T) {
	convey.Convey("Test SetWorkLoadHandlerFactory", t, func() {
		convey.Convey("Should set WorkLoadHandlerFactory", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			factory := &workload.WorkLoadHandlerFactory{}

			rescheduler.SetWorkLoadHandlerFactory(factory)

			convey.So(rescheduler.workLoadHandlerFactory, convey.ShouldEqual, factory)
		})
	})
}

func TestRescheduler_isValidInferPod(t *testing.T) {
	convey.Convey("Test isValidInferPod", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

		convey.Convey("Should return false when pod has no operator label", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{})
			result := rescheduler.isValidInferPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return false when operator label is not true", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey: "false",
			})
			result := rescheduler.isValidInferPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return false when pod has no infer service name", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:         common.TrueBool,
				common.InstanceSetNameLabelKey: "test-role",
				common.InstanceIndexLabelKey:   "0",
			})
			result := rescheduler.isValidInferPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return false when pod has no instanceSetName label", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceIndexLabelKey:    "0",
			})
			result := rescheduler.isValidInferPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return false when pod has no instanceIndex label", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
			})
			result := rescheduler.isValidInferPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return true for valid infer pod", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			result := rescheduler.isValidInferPod(pod)
			convey.So(result, convey.ShouldBeTrue)
		})
	})
}

func TestRescheduler_isValidFaultPod(t *testing.T) {
	convey.Convey("Test isValidFaultPod", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

		convey.Convey("Should return false when pod is not valid infer pod", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{})
			result := rescheduler.isValidFaultPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return false when pod has no unhealthy status", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			result := rescheduler.isValidFaultPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return false when pod is being deleted", func() {
			now := metav1.Now()
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			pod.DeletionTimestamp = &now
			result := rescheduler.isValidFaultPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return true for valid fault pod", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			result := rescheduler.isValidFaultPod(pod)
			convey.So(result, convey.ShouldBeTrue)
		})

		convey.Convey("Should return true for failed pod with valid retry times", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.FaultRetryTimesLabelKey:  "1",
			})
			result := rescheduler.isValidFaultPod(pod)
			convey.So(result, convey.ShouldBeTrue)
		})

		convey.Convey("Should return false for failed pod with no retry times label", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			result := rescheduler.isValidFaultPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return false for failed pod with invalid retry times", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.FaultRetryTimesLabelKey:  "invalid",
			})
			result := rescheduler.isValidFaultPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})

		convey.Convey("Should return false for failed pod with negative retry times", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.FaultRetryTimesLabelKey:  "-1",
			})
			result := rescheduler.isValidFaultPod(pod)
			convey.So(result, convey.ShouldBeFalse)
		})
	})
}

func TestRescheduler_handlePodUpdate(t *testing.T) {
	convey.Convey("Test handlePodUpdate", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

		convey.Convey("Should skip when new object is not a pod", func() {
			rescheduler.handlePodUpdate("not-a-pod", "not-a-pod")
		})

		convey.Convey("Should skip when pod is not valid fault pod", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{})
			rescheduler.handlePodUpdate(nil, pod)
		})
	})
}

func TestRescheduler_handlePodDelete(t *testing.T) {
	convey.Convey("Test handlePodDelete", t, func() {
		convey.Convey("Should skip when object is not a pod", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			// should not panic and should do nothing
			rescheduler.handlePodDelete("not-a-pod")
		})

		convey.Convey("Should skip when pod is not a valid infer pod", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			pod := createTestPod("test-pod", "default", nil, map[string]string{})
			rescheduler.handlePodDelete(pod)
			// nothing should be recorded
			rescheduler.Lock()
			recorded := len(rescheduler.faultWorkLoadMap)
			rescheduler.Unlock()
			convey.So(recorded, convey.ShouldEqual, 0)
		})

		convey.Convey("Should skip when instanceSet is not found (cannot determine gang schedule)", func() {
			// no instanceSet in fakeClient, isGangScheduled returns false
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			rescheduler.handlePodDelete(pod)
			rescheduler.Lock()
			recorded := len(rescheduler.faultWorkLoadMap)
			rescheduler.Unlock()
			convey.So(recorded, convey.ShouldEqual, 0)
		})

		convey.Convey("Should skip when gang scheduling is not configured on instanceSet", func() {
			instanceSet := createTestInstanceSet("test-service-test-role", "default", nil)
			// no GangScheduleLabelKey=true on instanceSet
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			rescheduler.handlePodDelete(pod)
			rescheduler.Lock()
			recorded := len(rescheduler.faultWorkLoadMap)
			rescheduler.Unlock()
			convey.So(recorded, convey.ShouldEqual, 0)
		})

		convey.Convey("Should record fault and not panic when pod has no "+
			"PodStatusAnnotation (healthy pod force-deleted)", func() {
			instanceSet := createTestInstanceSet("test-service-test-role", "default", nil)
			instanceSet.Labels[common.GangScheduleLabelKey] = common.TrueBool
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			factory := &workload.WorkLoadHandlerFactory{}
			rescheduler.SetWorkLoadHandlerFactory(factory)
			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler",
				createMockWorkLoadHandler(), nil)
			defer patches.Reset()

			// pod has no PodStatusAnnotationKey at all (nil annotations)
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})

			rescheduler.handlePodDelete(pod)

			// should be recorded with empty fault reason
			expected := faultWorkLoad{
				NamespacedName: types.NamespacedName{
					Namespace: "default", Name: "test-service-test-role-0"},
				instanceSetName: "test-service-test-role",
			}
			rescheduler.Lock()
			reason, exists := rescheduler.faultWorkLoadMap[expected]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeTrue)
			convey.So(reason, convey.ShouldEqual, "")
		})
	})
}

func TestRescheduler_processFaultEvent(t *testing.T) {
	convey.Convey("Test processFaultEvent", t, func() {
		convey.Convey("Should return error when instanceSet not found", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

			err := rescheduler.processFaultEvent(pod)

			convey.So(err, convey.ShouldNotBeNil)
			convey.So(err.Error(), convey.ShouldContainSubstring, "failed to get instance set")
		})

		convey.Convey("Should record fault successfully and trigger reconcile", func() {
			instanceSet := createTestInstanceSet("test-service-test-role", "default", nil)
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			factory := &workload.WorkLoadHandlerFactory{}
			rescheduler.SetWorkLoadHandlerFactory(factory)

			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", createMockWorkLoadHandler(), nil)
			defer patches.Reset()

			err := rescheduler.processFaultEvent(pod)

			convey.So(err, convey.ShouldBeNil)

			// Verify fault was recorded
			expectedFaultWorkLoad := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-service-test-role-0"},
				instanceSetName: "test-service-test-role",
			}
			rescheduler.Lock()
			_, exists := rescheduler.faultWorkLoadMap[expectedFaultWorkLoad]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeTrue)
		})

		convey.Convey("Should skip when workload already recorded", func() {
			instanceSet := createTestInstanceSet("test-service-test-role", "default", nil)
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

			// Pre-record the fault
			expectedFaultWorkLoad := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-service-test-role-0"},
				instanceSetName: "test-service-test-role",
			}
			rescheduler.faultWorkLoadMap[expectedFaultWorkLoad] = common.CommonUnhealthyStatus

			err := rescheduler.processFaultEvent(pod)

			convey.So(err, convey.ShouldBeNil)
		})

		convey.Convey("Should record retry times for failed pod", func() {
			instanceSet := createTestInstanceSet("test-service-test-role", "default", nil)
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed,
			}, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.FaultRetryTimesLabelKey:  "3",
			})
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			factory := &workload.WorkLoadHandlerFactory{}
			rescheduler.SetWorkLoadHandlerFactory(factory)

			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", createMockWorkLoadHandler(), nil)
			defer patches.Reset()

			err := rescheduler.processFaultEvent(pod)

			convey.So(err, convey.ShouldBeNil)

			expectedFaultWorkLoad := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-service-test-role-0"},
				instanceSetName: "test-service-test-role",
			}
			rescheduler.Lock()
			retryTimes, exists := rescheduler.faultRetryTimesMap[expectedFaultWorkLoad]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeTrue)
			convey.So(retryTimes, convey.ShouldEqual, 3)
		})
	})
}

func TestRescheduler_recordWorkLoadFault(t *testing.T) {
	convey.Convey("Test recordWorkLoadFault", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

		convey.Convey("Should return true when workload already recorded", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
			}, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			workLoadName := "test-service-test-role-0"
			instanceSetName := "test-service-test-role"
			expectedFaultWorkLoad := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: workLoadName},
				instanceSetName: instanceSetName,
			}
			rescheduler.faultWorkLoadMap[expectedFaultWorkLoad] = common.CommonUnhealthyStatus

			done := rescheduler.recordWorkLoadFault(pod, workLoadName, instanceSetName)

			convey.So(done, convey.ShouldBeTrue)
		})

		convey.Convey("Should return false and record fault when not already recorded", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
			}, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			workLoadName := "test-service-test-role-0"
			instanceSetName := "test-service-test-role"

			done := rescheduler.recordWorkLoadFault(pod, workLoadName, instanceSetName)

			convey.So(done, convey.ShouldBeFalse)

			expectedFaultWorkLoad := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: workLoadName},
				instanceSetName: instanceSetName,
			}
			rescheduler.Lock()
			_, exists := rescheduler.faultWorkLoadMap[expectedFaultWorkLoad]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeTrue)
		})

		convey.Convey("Should record retry times for failed pod", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed,
			}, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.FaultRetryTimesLabelKey:  "5",
			})
			workLoadName := "test-service-test-role-0"
			instanceSetName := "test-service-test-role"

			done := rescheduler.recordWorkLoadFault(pod, workLoadName, instanceSetName)

			convey.So(done, convey.ShouldBeFalse)

			expectedFaultWorkLoad := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: workLoadName},
				instanceSetName: instanceSetName,
			}
			rescheduler.Lock()
			retryTimes, exists := rescheduler.faultRetryTimesMap[expectedFaultWorkLoad]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeTrue)
			convey.So(retryTimes, convey.ShouldEqual, 5)
		})

		convey.Convey("Should not overwrite existing retry times", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed,
			}, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.FaultRetryTimesLabelKey:  "3",
			})
			workLoadName := "test-service-test-role-0"
			instanceSetName := "test-service-test-role"
			expectedFaultWorkLoad := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: workLoadName},
				instanceSetName: instanceSetName,
			}
			rescheduler.faultRetryTimesMap[expectedFaultWorkLoad] = 10

			done := rescheduler.recordWorkLoadFault(pod, workLoadName, instanceSetName)

			convey.So(done, convey.ShouldBeFalse)

			rescheduler.Lock()
			retryTimes, exists := rescheduler.faultRetryTimesMap[expectedFaultWorkLoad]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeTrue)
			convey.So(retryTimes, convey.ShouldEqual, 10)
		})

		convey.Convey("Should release lock when workload already recorded", func() {
			pod := createTestPod("test-pod", "default", map[string]string{
				common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
			}, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			workLoadName := "test-service-test-role-0"
			instanceSetName := "test-service-test-role"
			expectedFaultWorkLoad := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: workLoadName},
				instanceSetName: instanceSetName,
			}
			rescheduler.faultWorkLoadMap[expectedFaultWorkLoad] = common.CommonUnhealthyStatus

			done := rescheduler.recordWorkLoadFault(pod, workLoadName, instanceSetName)
			convey.So(done, convey.ShouldBeTrue)

			// Regression: early-return path must release the lock.
			// If the lock leaked, TryLock never succeeds (blocked until
			// test timeout), and the test fails.
			locked := make(chan struct{})
			go func() {
				rescheduler.Lock()
				rescheduler.Unlock()
				close(locked)
			}()
			select {
			case <-locked:
				convey.So(true, convey.ShouldBeTrue)
			case <-time.After(3 * time.Second):
				convey.So("lock leaked after early return", convey.ShouldBeNil)
			}
		})
	})
}

func TestRescheduler_getWorkLoadNameAndInstanceSetName(t *testing.T) {
	convey.Convey("Test getWorkLoadNameAndInstanceSetName", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

		convey.Convey("Should return correct workload name and instanceSet name", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "42",
			})

			workLoadName, instanceSetName := rescheduler.getWorkLoadNameAndInstanceSetName(pod)

			convey.So(workLoadName, convey.ShouldEqual, "test-service-test-role-42")
			convey.So(instanceSetName, convey.ShouldEqual, "test-service-test-role")
		})
	})
}

func TestRescheduler_getFaultWorkLoad(t *testing.T) {
	convey.Convey("Test getFaultWorkLoad", t, func() {
		convey.Convey("Should return empty map when no fault workloads", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)

			faultMap, err := rescheduler.getFaultWorkLoad(context.Background(), instanceSet, createMockWorkLoadHandler())

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(faultMap), convey.ShouldEqual, 0)
		})

		convey.Convey("Should return fault workloads", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)

			mockHandler := &mockWorkLoadHandler{
				workLoadList: []workload.WorkLoadInterface{
					&mockWorkLoadInterface{
						ObjectMeta: metav1.ObjectMeta{
							Name:      "test-workload",
							Namespace: "default",
						},
						replicas: 1,
						ready:    true,
					},
				},
				returnError: false,
			}

			faultWorkLoadKey := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-workload"},
				instanceSetName: instanceSet.Name,
			}
			rescheduler.faultWorkLoadMap[faultWorkLoadKey] = common.CommonUnhealthyStatus

			faultMap, err := rescheduler.getFaultWorkLoad(context.Background(), instanceSet, mockHandler)

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(faultMap), convey.ShouldEqual, 1)
			convey.So(faultMap[faultWorkLoadKey], convey.ShouldEqual, common.CommonUnhealthyStatus)
		})

		convey.Convey("Should return error when ListWorkLoad fails", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)

			mockHandler := &mockWorkLoadHandler{
				listWorkLoadError: fmt.Errorf("failed to list workloads"),
				returnError:       true,
			}

			_, err := rescheduler.getFaultWorkLoad(context.Background(), instanceSet, mockHandler)

			convey.So(err, convey.ShouldNotBeNil)
			convey.So(err.Error(), convey.ShouldContainSubstring, "failed to list all workload")
		})
	})
}

func TestRescheduler_processPrioritySetting(t *testing.T) {
	convey.Convey("Test processPrioritySetting", t, func() {
		convey.Convey("Should return empty when no priority", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)

			result, err := rescheduler.processPrioritySetting(context.Background(), instanceSet, createMockWorkLoadHandler())

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(result), convey.ShouldEqual, 0)
		})

		convey.Convey("Should return empty when priority strategy not set", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			priority := int32(100)
			instanceSet := createTestInstanceSet("test-is", "default", &priority)

			result, err := rescheduler.processPrioritySetting(context.Background(), instanceSet, createMockWorkLoadHandler())

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(result), convey.ShouldEqual, 0)
		})

		convey.Convey("Should return error when no infer service label", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			priority := int32(100)
			instanceSet := createTestInstanceSet("test-is", "default", &priority)
			instanceSet.Labels = map[string]string{
				common.PrioritySchedulingStrategyLabelKey: common.SchedulingStrategyPriority,
			}

			_, err := rescheduler.processPrioritySetting(context.Background(), instanceSet, createMockWorkLoadHandler())

			convey.So(err, convey.ShouldNotBeNil)
			convey.So(err.Error(), convey.ShouldContainSubstring, "instance set does not have infer service label")
		})

		convey.Convey("Should process priority successfully", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			priority := int32(100)
			instanceSet := createTestInstanceSet("test-is", "default", &priority)
			instanceSet.Labels[common.PrioritySchedulingStrategyLabelKey] = common.SchedulingStrategyPriority

			result, err := rescheduler.processPrioritySetting(context.Background(), instanceSet, createMockWorkLoadHandler())

			convey.So(err, convey.ShouldBeNil)
			convey.So(result, convey.ShouldNotBeNil)
		})
	})
}

func TestRescheduler_deleteOtherWorkLoad(t *testing.T) {
	convey.Convey("Test deleteOtherWorkLoad", t, func() {
		convey.Convey("Should return error when listing InstanceSet fails", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			patches := gomonkey.ApplyMethodReturn(fakeClient, "List", fmt.Errorf("failed to list InstanceSet"))
			defer patches.Reset()
			_, err := rescheduler.deleteOtherWorkLoad(context.Background(), 100, "default", "test-service", createMockWorkLoadHandler())

			convey.So(err, convey.ShouldNotBeNil)
		})

		convey.Convey("Should skip when no unready low priority instance sets", func() {
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

			result, err := rescheduler.deleteOtherWorkLoad(context.Background(), 100, "default", "test-service", createMockWorkLoadHandler())

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(result), convey.ShouldEqual, 0)
		})

		convey.Convey("Should delete unready low priority workloads", func() {
			lowPriority := int32(200)
			instanceSet := createTestInstanceSet("test-is", "default", &lowPriority)
			instanceSet.Status.ReadyReplicas = 0
			instanceSet.Status.Replicas = 1
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

			result, err := rescheduler.deleteOtherWorkLoad(context.Background(), 100, "default", "test-service", createMockWorkLoadHandler())

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(result), convey.ShouldEqual, 1)
		})

		convey.Convey("Should skip when other priority is nil", func() {
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			instanceSet.Status.ReadyReplicas = 0
			instanceSet.Status.Replicas = 1
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

			result, err := rescheduler.deleteOtherWorkLoad(context.Background(), 100, "default", "test-service", createMockWorkLoadHandler())

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(result), convey.ShouldEqual, 0)
		})

		convey.Convey("Should skip when other priority is lower but instance is ready", func() {
			lowPriority := int32(200)
			instanceSet := createTestInstanceSet("test-is", "default", &lowPriority)
			instanceSet.Status.ReadyReplicas = 1
			instanceSet.Status.Replicas = 1
			fakeClient := newFakeClient(instanceSet)
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)

			result, err := rescheduler.deleteOtherWorkLoad(context.Background(), 100, "default", "test-service", createMockWorkLoadHandler())

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(result), convey.ShouldEqual, 0)
		})
	})
}

func TestRescheduler_deleteFaultWorkLoad(t *testing.T) {
	convey.Convey("Test deleteFaultWorkLoad", t, func() {
		convey.Convey("Should return error when deleting workload fails", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			faultMap := make(map[faultWorkLoad]string)
			err := rescheduler.deleteFaultWorkLoad(context.Background(), instanceSet, createMockWorkLoadHandlerWithError(), faultMap)

			convey.So(err, convey.ShouldNotBeNil)
		})

		convey.Convey("Should delete fault workloads successfully", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			faultMap := make(map[faultWorkLoad]string)
			faultWorkLoadKey := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-workload"},
				instanceSetName: instanceSet.Name,
			}
			faultMap[faultWorkLoadKey] = common.CommonUnhealthyStatus

			err := rescheduler.deleteFaultWorkLoad(context.Background(), instanceSet, createMockWorkLoadHandler(), faultMap)

			convey.So(err, convey.ShouldBeNil)
		})

		convey.Convey("Should decrement retry times for failed pod", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			faultMap := make(map[faultWorkLoad]string)
			faultWorkLoadKey := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-workload"},
				instanceSetName: instanceSet.Name,
			}
			faultMap[faultWorkLoadKey] = common.CommonUnhealthyStatus + "-" + common.PodFailed
			rescheduler.faultRetryTimesMap[faultWorkLoadKey] = 3

			err := rescheduler.deleteFaultWorkLoad(context.Background(), instanceSet, createMockWorkLoadHandler(), faultMap)

			convey.So(err, convey.ShouldBeNil)
			rescheduler.Lock()
			retryTimes, exists := rescheduler.faultRetryTimesMap[faultWorkLoadKey]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeTrue)
			convey.So(retryTimes, convey.ShouldEqual, 2)
		})

		convey.Convey("Should not decrement retry times when retry times is zero", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			faultMap := make(map[faultWorkLoad]string)
			faultWorkLoadKey := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-workload"},
				instanceSetName: instanceSet.Name,
			}
			faultMap[faultWorkLoadKey] = common.CommonUnhealthyStatus + "-" + common.PodFailed
			rescheduler.faultRetryTimesMap[faultWorkLoadKey] = 0

			err := rescheduler.deleteFaultWorkLoad(context.Background(), instanceSet, createMockWorkLoadHandler(), faultMap)

			convey.So(err, convey.ShouldBeNil)
			rescheduler.Lock()
			retryTimes, exists := rescheduler.faultRetryTimesMap[faultWorkLoadKey]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeTrue)
			convey.So(retryTimes, convey.ShouldEqual, 0)
		})
	})
}

func TestRescheduler_DoRescheduling(t *testing.T) {
	convey.Convey("Test DoRescheduling", t, func() {
		convey.Convey("Should return error when WorkLoadTypeToGVK fails", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			instanceSet.Spec.WorkloadTypeMeta = v1.WorkloadType{Kind: "Invalid"}
			patch := gomonkey.ApplyFuncReturn(schema.ParseGroupVersion, nil, fmt.Errorf("failed to parse group version"))
			defer patch.Reset()
			_, err := rescheduler.DoRescheduling(context.Background(), instanceSet)

			convey.So(err, convey.ShouldNotBeNil)
		})

		convey.Convey("Should return error when GetWorkLoadHandler fails", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			factory := &workload.WorkLoadHandlerFactory{}
			rescheduler.SetWorkLoadHandlerFactory(factory)
			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", nil, fmt.Errorf("failed to get WorkLoadHandler"))
			defer patches.Reset()

			_, err := rescheduler.DoRescheduling(context.Background(), instanceSet)

			convey.So(err, convey.ShouldNotBeNil)
		})

		convey.Convey("Should return empty when no fault workloads", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			factory := &workload.WorkLoadHandlerFactory{}

			mockHandler := createMockWorkLoadHandler()
			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", mockHandler, nil)
			defer patches.Reset()

			rescheduler.SetWorkLoadHandlerFactory(factory)

			result, err := rescheduler.DoRescheduling(context.Background(), instanceSet)

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(result), convey.ShouldEqual, 0)
		})

		convey.Convey("Should process rescheduling successfully", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			factory := &workload.WorkLoadHandlerFactory{}

			mockHandler := &mockWorkLoadHandler{
				workLoadList: []workload.WorkLoadInterface{
					&mockWorkLoadInterface{
						ObjectMeta: metav1.ObjectMeta{
							Name:      "test-workload",
							Namespace: "default",
						},
						replicas: 1,
						ready:    true,
					},
				},
				returnError: false,
			}

			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", mockHandler, nil)
			defer patches.Reset()

			rescheduler.SetWorkLoadHandlerFactory(factory)

			faultWorkLoadKey := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-workload"},
				instanceSetName: instanceSet.Name,
			}
			rescheduler.faultWorkLoadMap[faultWorkLoadKey] = common.CommonUnhealthyStatus

			result, err := rescheduler.DoRescheduling(context.Background(), instanceSet)

			convey.So(err, convey.ShouldBeNil)
			convey.So(len(result), convey.ShouldEqual, 1)

			// Verify fault was removed from map
			rescheduler.Lock()
			_, exists := rescheduler.faultWorkLoadMap[faultWorkLoadKey]
			rescheduler.Unlock()
			convey.So(exists, convey.ShouldBeFalse)
		})

	})
}

func TestGetNamespacedNameList(t *testing.T) {
	convey.Convey("Test getNamespacedNameList", t, func() {
		convey.Convey("Should return empty map for empty workload list", func() {
			result := getNamespacedNameList([]workload.WorkLoadInterface{})
			convey.So(len(result), convey.ShouldEqual, 0)
		})

		convey.Convey("Should return namespaced name map", func() {
			mockWorkLoad := &mockWorkLoadInterface{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-workload",
					Namespace: "default",
				},
			}
			result := getNamespacedNameList([]workload.WorkLoadInterface{mockWorkLoad})
			convey.So(len(result), convey.ShouldEqual, 1)
			_, exists := result[types.NamespacedName{Namespace: "default", Name: "test-workload"}]
			convey.So(exists, convey.ShouldBeTrue)
		})
	})
}

func TestRescheduler_triggerInstanceSetReconcile(t *testing.T) {
	convey.Convey("Test triggerInstanceSetReconcile", t, func() {
		convey.Convey("Should return error when WorkLoadTypeToGVK fails", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			instanceSet.Spec.WorkloadTypeMeta = v1.WorkloadType{Kind: "Invalid"}
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			patch := gomonkey.ApplyFuncReturn(schema.ParseGroupVersion, nil, fmt.Errorf("failed to parse group version"))
			defer patch.Reset()
			err := rescheduler.triggerInstanceSetReconcile(context.Background(), instanceSet, pod, "test-workload")

			convey.So(err, convey.ShouldNotBeNil)
		})

		convey.Convey("Should return error when GetWorkLoadHandler fails", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			factory := &workload.WorkLoadHandlerFactory{}
			rescheduler.SetWorkLoadHandlerFactory(factory)

			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", nil, fmt.Errorf("failed to get workload handler"))
			defer patches.Reset()

			err := rescheduler.triggerInstanceSetReconcile(context.Background(), instanceSet, pod, "test-workload")

			convey.So(err, convey.ShouldNotBeNil)
		})

		convey.Convey("Should return error when UpdateWorkLoad fails", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			factory := &workload.WorkLoadHandlerFactory{}

			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", createMockWorkLoadHandlerWithError(), nil)
			defer patches.Reset()

			rescheduler.SetWorkLoadHandlerFactory(factory)

			err := rescheduler.triggerInstanceSetReconcile(context.Background(), instanceSet, pod, "test-workload")

			convey.So(err, convey.ShouldNotBeNil)
		})

		convey.Convey("Should trigger reconcile successfully", func() {
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			instanceSet := createTestInstanceSet("test-is", "default", nil)
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			factory := &workload.WorkLoadHandlerFactory{}

			patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", createMockWorkLoadHandler(), nil)
			defer patches.Reset()

			rescheduler.SetWorkLoadHandlerFactory(factory)

			err := rescheduler.triggerInstanceSetReconcile(context.Background(), instanceSet, pod, "test-workload")

			convey.So(err, convey.ShouldBeNil)
		})
	})
}

func TestRescheduler_CleanupWithInstanceSetDeletion(t *testing.T) {
	convey.Convey("Test CleanupWithInstanceSetDeletion", t, func() {
		rescheduler := NewRescheduler(newFakeClient(), common.FaultRetryTimesCleanupInterval)
		target := faultWorkLoad{
			NamespacedName:  types.NamespacedName{Namespace: "default", Name: "workload1"},
			instanceSetName: "test-set-1",
		}
		sameNamespaceOtherSet := faultWorkLoad{
			NamespacedName:  types.NamespacedName{Namespace: "default", Name: "workload2"},
			instanceSetName: "test-set-2",
		}
		otherNamespaceSameSet := faultWorkLoad{
			NamespacedName:  types.NamespacedName{Namespace: "other", Name: "workload1"},
			instanceSetName: "test-set-1",
		}
		records := map[faultWorkLoad]int{
			target:                3,
			sameNamespaceOtherSet: 5,
			otherNamespaceSameSet: 7,
		}
		for workload, retryTimes := range records {
			rescheduler.faultWorkLoadMap[workload] = common.CommonUnhealthyStatus
			rescheduler.faultRetryTimesMap[workload] = retryTimes
		}

		rescheduler.CleanupWithInstanceSetDeletion(types.NamespacedName{Namespace: "default", Name: "test-set-1"})

		for workload, retryTimes := range records {
			_, exists := rescheduler.faultWorkLoadMap[workload]
			if workload == target {
				convey.So(exists, convey.ShouldBeFalse)
				_, exists = rescheduler.faultRetryTimesMap[workload]
				convey.So(exists, convey.ShouldBeFalse)
				continue
			}
			convey.So(exists, convey.ShouldBeTrue)
			convey.So(rescheduler.faultRetryTimesMap[workload], convey.ShouldEqual, retryTimes)
		}
	})
}

func TestRescheduler_RetryTimesExhausted(t *testing.T) {
	convey.Convey("Test Rescheduler when retry times exhausted", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
		instanceSet := createTestInstanceSet("test-is", "default", nil)
		faultMap := make(map[faultWorkLoad]string)
		faultWorkLoadKey := faultWorkLoad{
			NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-workload"},
			instanceSetName: instanceSet.Name,
		}
		faultMap[faultWorkLoadKey] = common.CommonUnhealthyStatus + "-" + common.PodFailed
		rescheduler.faultRetryTimesMap[faultWorkLoadKey] = 0

		err := rescheduler.deleteFaultWorkLoad(context.Background(), instanceSet, createMockWorkLoadHandler(), faultMap)
		convey.So(err, convey.ShouldBeNil)

		rescheduler.Lock()
		retryTimes, exists := rescheduler.faultRetryTimesMap[faultWorkLoadKey]
		rescheduler.Unlock()
		convey.So(exists, convey.ShouldBeTrue)
		convey.So(retryTimes, convey.ShouldEqual, 0)
	})
}

func TestRescheduler_MultipleFaultWorkLoads(t *testing.T) {
	convey.Convey("Test Rescheduler with multiple fault workloads", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
		instanceSet := createTestInstanceSet("test-is", "default", nil)
		factory := &workload.WorkLoadHandlerFactory{}

		mockHandler := &mockWorkLoadHandler{
			workLoadList: []workload.WorkLoadInterface{
				&mockWorkLoadInterface{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "workload-1",
						Namespace: "default",
					},
					replicas: 1,
					ready:    true,
				},
				&mockWorkLoadInterface{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "workload-2",
						Namespace: "default",
					},
					replicas: 1,
					ready:    false,
				},
			},
			returnError: false,
		}

		patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", mockHandler, nil)
		defer patches.Reset()

		rescheduler.SetWorkLoadHandlerFactory(factory)

		faultWorkLoadKey1 := faultWorkLoad{
			NamespacedName:  types.NamespacedName{Namespace: "default", Name: "workload-1"},
			instanceSetName: instanceSet.Name,
		}
		faultWorkLoadKey2 := faultWorkLoad{
			NamespacedName:  types.NamespacedName{Namespace: "default", Name: "workload-2"},
			instanceSetName: instanceSet.Name,
		}
		rescheduler.faultWorkLoadMap[faultWorkLoadKey1] = common.CommonUnhealthyStatus
		rescheduler.faultWorkLoadMap[faultWorkLoadKey2] = common.CommonUnhealthyStatus
		rescheduler.faultRetryTimesMap[faultWorkLoadKey1] = 3
		rescheduler.faultRetryTimesMap[faultWorkLoadKey2] = 5

		result, err := rescheduler.DoRescheduling(context.Background(), instanceSet)
		convey.So(err, convey.ShouldBeNil)
		convey.So(len(result), convey.ShouldEqual, 1)

		rescheduler.Lock()
		_, exists1 := rescheduler.faultWorkLoadMap[faultWorkLoadKey1]
		_, exists2 := rescheduler.faultWorkLoadMap[faultWorkLoadKey2]
		rescheduler.Unlock()
		convey.So(exists1, convey.ShouldBeFalse)
		convey.So(exists2, convey.ShouldBeFalse)
	})
}

func TestRescheduler_HandlePodUpdateWithValidPod(t *testing.T) {
	convey.Convey("Test handlePodUpdate with valid fault pod", t, func() {
		instanceSet := createTestInstanceSet("test-service-test-role", "default", nil)
		fakeClient := newFakeClient(instanceSet)
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
		factory := &workload.WorkLoadHandlerFactory{}
		rescheduler.SetWorkLoadHandlerFactory(factory)

		newPod := createTestPod("test-pod", "default", map[string]string{
			common.PodStatusAnnotationKey: common.CommonUnhealthyStatus,
		}, map[string]string{
			common.OperatorNameKey:          common.TrueBool,
			common.InferServiceNameLabelKey: "test-service",
			common.InstanceSetNameLabelKey:  "test-role",
			common.InstanceIndexLabelKey:    "0",
		})

		patches := gomonkey.ApplyMethodReturn(factory, "GetWorkLoadHandler", createMockWorkLoadHandler(), nil)
		defer patches.Reset()

		rescheduler.handlePodUpdate(nil, newPod)

		expectedFaultWorkLoad := faultWorkLoad{
			NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-service-test-role-0"},
			instanceSetName: "test-service-test-role",
		}
		rescheduler.Lock()
		_, exists := rescheduler.faultWorkLoadMap[expectedFaultWorkLoad]
		rescheduler.Unlock()
		convey.So(exists, convey.ShouldBeTrue)
	})
}

func TestRescheduler_ProcessPriorityWithHighPriority(t *testing.T) {
	convey.Convey("Test processPrioritySetting with high priority", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
		highPriority := int32(1)
		instanceSet := createTestInstanceSet("test-is", "default", &highPriority)
		instanceSet.Labels[common.PrioritySchedulingStrategyLabelKey] = common.SchedulingStrategyPriority

		result, err := rescheduler.processPrioritySetting(context.Background(), instanceSet, createMockWorkLoadHandler())
		convey.So(err, convey.ShouldBeNil)
		convey.So(result, convey.ShouldNotBeNil)
	})
}

func TestRescheduler_ProcessPriorityWithLowPriority(t *testing.T) {
	convey.Convey("Test processPrioritySetting with low priority", t, func() {
		fakeClient := newFakeClient()
		rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
		lowPriority := int32(100)
		instanceSet := createTestInstanceSet("test-is", "default", &lowPriority)
		instanceSet.Labels[common.PrioritySchedulingStrategyLabelKey] = common.SchedulingStrategyPriority

		result, err := rescheduler.processPrioritySetting(context.Background(), instanceSet, createMockWorkLoadHandler())
		convey.So(err, convey.ShouldBeNil)
		convey.So(result, convey.ShouldNotBeNil)
	})
}

// createFaultPodWithMode creates a fault pod carrying only the fault-scheduling label.
func createFaultPodWithMode(mode string) *corev1.Pod {
	return createTestPod("test-pod", "default", nil, map[string]string{
		common.FaultSchedulingLabelKey: mode,
	})
}

// isPodDeleted returns true when the pod no longer exists in the cluster.
func isPodDeleted(c client.Client, name string) bool {
	err := c.Get(context.Background(),
		types.NamespacedName{Namespace: "default", Name: name}, &corev1.Pod{})
	return apierrors.IsNotFound(err)
}

func TestRescheduler_isPodLevelRescheduling(t *testing.T) {
	convey.Convey("Test isPodLevelRescheduling", t, func() {
		rescheduler := NewRescheduler(newFakeClient(), common.FaultRetryTimesCleanupInterval)
		convey.Convey("Should return true when pod has pod-rescheduling=on label", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.PodReschedulingLabelKey:  common.PodReschedulingOn,
			})
			convey.So(rescheduler.isPodLevelRescheduling(pod), convey.ShouldBeTrue)
		})
		convey.Convey("Should return false when pod has no pod-rescheduling label", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
			})
			convey.So(rescheduler.isPodLevelRescheduling(pod), convey.ShouldBeFalse)
		})
		convey.Convey("Should return false when pod has non-on pod-rescheduling label", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.PodReschedulingLabelKey:  "off",
			})
			convey.So(rescheduler.isPodLevelRescheduling(pod), convey.ShouldBeFalse)
		})
	})
}

func TestRescheduler_processPodLevelRescheduling(t *testing.T) {
	convey.Convey("Test processPodLevelRescheduling", t, func() {
		workLoadName, instanceSetName := "test-service-test-role-0", "test-service-test-role"
		faultKey := faultWorkLoad{
			NamespacedName:  types.NamespacedName{Namespace: "default", Name: workLoadName},
			instanceSetName: instanceSetName,
		}
		convey.Convey("Should init and decrement retry times for pod-failed fault then delete", func() {
			pod := createFaultPodWithMode(common.ExternalForcePodFailedReschedulingValue)
			pod.Annotations = map[string]string{common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed}
			pod.Labels[common.FaultRetryTimesLabelKey] = "2"
			rescheduler := NewRescheduler(newFakeClient(pod), common.FaultRetryTimesCleanupInterval)
			err := rescheduler.processPodLevelRescheduling(pod, workLoadName, instanceSetName)
			convey.So(err, convey.ShouldBeNil)
			rescheduler.Lock()
			convey.So(rescheduler.faultRetryTimesMap[faultKey], convey.ShouldEqual, 1)
			rescheduler.Unlock()
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeTrue)
		})
		convey.Convey("Should skip deletion when retry times are exhausted for pod-failed fault", func() {
			pod := createFaultPodWithMode(common.ExternalForceReschedulingValue)
			pod.Annotations = map[string]string{common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed}
			rescheduler := NewRescheduler(newFakeClient(pod), common.FaultRetryTimesCleanupInterval)
			rescheduler.faultRetryTimesMap[faultKey] = 0
			err := rescheduler.processPodLevelRescheduling(pod, workLoadName, instanceSetName)
			convey.So(err, convey.ShouldBeNil)
			rescheduler.Lock()
			convey.So(rescheduler.faultRetryTimesMap[faultKey], convey.ShouldEqual, 0)
			rescheduler.Unlock()
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeFalse)
		})
		convey.Convey("Should delete fault pod without consuming retry times for hardware fault", func() {
			pod := createFaultPodWithMode(common.ExternalForceReschedulingValue)
			pod.Annotations = map[string]string{common.PodStatusAnnotationKey: common.CommonUnhealthyStatus}
			rescheduler := NewRescheduler(newFakeClient(pod), common.FaultRetryTimesCleanupInterval)
			rescheduler.faultRetryTimesMap[faultKey] = 2
			err := rescheduler.processPodLevelRescheduling(pod, workLoadName, instanceSetName)
			convey.So(err, convey.ShouldBeNil)
			rescheduler.Lock()
			convey.So(rescheduler.faultRetryTimesMap[faultKey], convey.ShouldEqual, 2)
			rescheduler.Unlock()
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeTrue)
		})
	})
}

func TestRescheduler_deleteFaultPod(t *testing.T) {
	convey.Convey("Test deleteFaultPod", t, func() {
		convey.Convey("Should force delete pod immediately with external-force-pod-failed", func() {
			pod := createFaultPodWithMode(common.ExternalForcePodFailedReschedulingValue)
			rescheduler := NewRescheduler(newFakeClient(pod), common.FaultRetryTimesCleanupInterval)
			convey.So(rescheduler.deleteFaultPod(pod), convey.ShouldBeNil)
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeTrue)
		})
		convey.Convey("Should dispatch to graceful deletion with external-grace", func() {
			pod := createFaultPodWithMode(common.ExternalGraceReschedulingValue)
			grace := int64(1)
			pod.Spec.TerminationGracePeriodSeconds = &grace
			rescheduler := NewRescheduler(newFakeClient(pod), common.FaultRetryTimesCleanupInterval)
			convey.So(rescheduler.deleteFaultPod(pod), convey.ShouldBeNil)
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeTrue)
		})
		convey.Convey("Should tolerate NotFound when pod is already deleted", func() {
			pod := createFaultPodWithMode(common.ExternalForceReschedulingValue)
			rescheduler := NewRescheduler(newFakeClient(), common.FaultRetryTimesCleanupInterval)
			convey.So(rescheduler.deleteFaultPod(pod), convey.ShouldBeNil)
		})
	})
}

func TestRescheduler_gracefulDeleteFaultPod(t *testing.T) {
	convey.Convey("Test gracefulDeleteFaultPod", t, func() {
		convey.Convey("Should delete pod and return nil", func() {
			pod := createTestPod("test-pod", "default", nil, nil)
			grace := int64(1)
			pod.Spec.TerminationGracePeriodSeconds = &grace
			rescheduler := NewRescheduler(newFakeClient(pod), common.FaultRetryTimesCleanupInterval)
			convey.So(rescheduler.gracefulDeleteFaultPod(context.Background(), pod), convey.ShouldBeNil)
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeTrue)
		})
		convey.Convey("Should tolerate NotFound when pod does not exist", func() {
			pod := createTestPod("test-pod", "default", nil, nil)
			grace := int64(1)
			pod.Spec.TerminationGracePeriodSeconds = &grace
			rescheduler := NewRescheduler(newFakeClient(), common.FaultRetryTimesCleanupInterval)
			convey.So(rescheduler.gracefulDeleteFaultPod(context.Background(), pod), convey.ShouldBeNil)
		})
		convey.Convey("Should return error when delete fails", func() {
			pod := createTestPod("test-pod", "default", nil, nil)
			fakeClient := newFakeClient()
			rescheduler := NewRescheduler(fakeClient, common.FaultRetryTimesCleanupInterval)
			patches := gomonkey.ApplyMethodReturn(fakeClient, "Delete", fmt.Errorf("delete failed"))
			defer patches.Reset()
			err := rescheduler.gracefulDeleteFaultPod(context.Background(), pod)
			convey.So(err, convey.ShouldNotBeNil)
			convey.So(err.Error(), convey.ShouldContainSubstring, "failed to delete fault pod")
		})
	})
}

func TestRescheduler_forceDeleteFaultPodAfterGrace(t *testing.T) {
	convey.Convey("Test forceDeleteFaultPodAfterGrace", t, func() {
		convey.Convey("Should force delete remaining pod when uid matches", func() {
			pod := createTestPod("test-pod", "default", nil, nil)
			pod.UID = types.UID("test-uid-1")
			rescheduler := NewRescheduler(newFakeClient(pod), common.FaultRetryTimesCleanupInterval)
			var slept time.Duration
			patches := gomonkey.ApplyFunc(time.Sleep, func(d time.Duration) { slept = d })
			defer patches.Reset()
			rescheduler.forceDeleteFaultPodAfterGrace(context.Background(), "default", "test-pod", pod.UID, 5)
			convey.So(slept, convey.ShouldEqual, 5*time.Second)
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeTrue)
		})
		convey.Convey("Should skip force delete when pod recreated with different uid", func() {
			pod := createTestPod("test-pod", "default", nil, nil)
			pod.UID = types.UID("new-uid")
			rescheduler := NewRescheduler(newFakeClient(pod), common.FaultRetryTimesCleanupInterval)
			var slept time.Duration
			patches := gomonkey.ApplyFunc(time.Sleep, func(d time.Duration) { slept = d })
			defer patches.Reset()
			rescheduler.forceDeleteFaultPodAfterGrace(context.Background(), "default", "test-pod", types.UID("old-uid"), 5)
			convey.So(slept, convey.ShouldEqual, 5*time.Second)
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeFalse)
		})
		convey.Convey("Should skip force delete when pod is already gracefully deleted", func() {
			rescheduler := NewRescheduler(newFakeClient(), common.FaultRetryTimesCleanupInterval)
			rescheduler.forceDeleteFaultPodAfterGrace(context.Background(), "default", "test-pod", types.UID("test-uid-1"), 0)
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeTrue)
		})
	})
}

func TestRescheduler_handlePodDeleteWithPodLevelRescheduling(t *testing.T) {
	convey.Convey("Test handlePodDelete with pod-level rescheduling enabled", t, func() {
		pod := createTestPod("test-pod", "default", nil, map[string]string{
			common.OperatorNameKey:          common.TrueBool,
			common.InferServiceNameLabelKey: "test-service",
			common.InstanceSetNameLabelKey:  "test-role",
			common.InstanceIndexLabelKey:    "0",
			common.PodReschedulingLabelKey:  common.PodReschedulingOn,
		})
		convey.Convey("Should skip workload rebuild and not consume retry times", func() {
			instanceSet := createTestInstanceSet("test-service-test-role", "default", nil)
			instanceSet.Labels[common.GangScheduleLabelKey] = common.TrueBool
			rescheduler := NewRescheduler(newFakeClient(instanceSet), common.FaultRetryTimesCleanupInterval)
			faultKey := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-service-test-role-0"},
				instanceSetName: "test-service-test-role",
			}
			rescheduler.faultRetryTimesMap[faultKey] = 2
			rescheduler.handlePodDelete(pod)
			rescheduler.Lock()
			_, recorded := rescheduler.faultWorkLoadMap[faultKey]
			retryTimes := rescheduler.faultRetryTimesMap[faultKey]
			rescheduler.Unlock()
			convey.So(recorded, convey.ShouldBeFalse)
			convey.So(retryTimes, convey.ShouldEqual, 2)
		})
	})
}

func TestRescheduler_processFaultEventPodLevel(t *testing.T) {
	convey.Convey("Test processFaultEvent with pod-level rescheduling", t, func() {
		convey.Convey("Should delete fault pod only without recording workload fault", func() {
			pod := createTestPod("test-pod", "default", nil, map[string]string{
				common.OperatorNameKey:          common.TrueBool,
				common.InferServiceNameLabelKey: "test-service",
				common.InstanceSetNameLabelKey:  "test-role",
				common.InstanceIndexLabelKey:    "0",
				common.FaultSchedulingLabelKey:  common.ExternalForcePodFailedReschedulingValue,
				common.FaultRetryTimesLabelKey:  "2",
				common.PodReschedulingLabelKey:  common.PodReschedulingOn,
			})
			pod.Annotations = map[string]string{common.PodStatusAnnotationKey: common.CommonUnhealthyStatus + "-" + common.PodFailed}
			instanceSet := createTestInstanceSet("test-service-test-role", "default", nil)
			rescheduler := NewRescheduler(newFakeClient(instanceSet, pod), common.FaultRetryTimesCleanupInterval)
			err := rescheduler.processFaultEvent(pod)
			convey.So(err, convey.ShouldBeNil)
			faultKey := faultWorkLoad{
				NamespacedName:  types.NamespacedName{Namespace: "default", Name: "test-service-test-role-0"},
				instanceSetName: "test-service-test-role",
			}
			rescheduler.Lock()
			_, recorded := rescheduler.faultWorkLoadMap[faultKey]
			retryTimes := rescheduler.faultRetryTimesMap[faultKey]
			rescheduler.Unlock()
			convey.So(recorded, convey.ShouldBeFalse)
			convey.So(retryTimes, convey.ShouldEqual, 1)
			convey.So(isPodDeleted(rescheduler.client, "test-pod"), convey.ShouldBeTrue)
		})
	})
}
