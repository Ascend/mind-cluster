/* Copyright 2021-2023 Huawei Technologies Co., Ltd.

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

// Package container for monitoring containers' npu allocation
package container

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"syscall"

	"ascend-common/common-utils/hwlog"
	"ascend-common/common-utils/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	criv1 "k8s.io/cri-api/pkg/apis/runtime/v1"
	"k8s.io/cri-api/pkg/apis/runtime/v1alpha2"

	"huawei.com/npu-exporter/v6/collector/container/isula"
	"huawei.com/npu-exporter/v6/collector/container/v1"
	exporterutils "huawei.com/npu-exporter/v6/utils"
	"huawei.com/npu-exporter/v6/utils/logger"
)

const (
	labelK8sPodNamespace = "io.kubernetes.pod.namespace"
	labelK8sPodName      = "io.kubernetes.pod.name"
	labelContainerName   = "io.kubernetes.container.name"

	// DefaultIsuladAddr default isulad sock adress
	DefaultIsuladAddr = "unix:///run/isulad.sock"
	// DefaultDockerShim default docker shim sock address
	DefaultDockerShim = "unix:///run/dockershim.sock"
	// DefaultCRIDockerd default cri-dockerd  sock address
	DefaultCRIDockerd = "unix:///run/cri-dockerd.sock"
	// DefaultCrioAddr is the CRI-O socket endpoint required by the runtime configuration.
	DefaultCrioAddr = "unix:///var/run/crio/crio.sock"
	// DefaultContainerdAddr default containerd sock address
	DefaultContainerdAddr = "unix:///run/containerd/containerd.sock"
	// DefaultDockerAddr default docker containerd sock address
	DefaultDockerAddr    = "unix:///run/docker/containerd/docker-containerd.sock"
	defaultDockerOnEuler = "unix:///run/docker/containerd/containerd.sock"
	grpcHeader           = "containerd-namespace"
	unixPre              = "unix://"

	// IsulaContainer represents isula container type
	IsulaContainer = "isula"
	// CrioContainer represents CRI-O container type
	CrioContainer = "crio"
	// DefaultContainer represents default container type
	DefaultContainer   = "docker-containerd"
	excludePermissions = 0002

	criV1alpha2 = "runtime.v1alpha2.RuntimeService"
)

// CommonContainer wraps some common container attribute of isulad and containerd
type CommonContainer struct {
	Id     string
	Labels map[string]string
}

// RuntimeOperator wraps operations against container runtime
type RuntimeOperator interface {
	Init() error
	Close() error
	GetContainers(ctx context.Context) ([]*CommonContainer, error)
	GetContainerInfoByID(ctx context.Context, id string) (v1.Spec, error)
	GetIsulaContainerInfoByID(ctx context.Context, id string) (isula.ContainerJson, error)
	GetContainerPIDs(ctx context.Context, id string) ([]uint32, error)
	GetContainerType() string
}

const (
	// criVersionV1alpha2 represents CRI v1alpha2 version
	criVersionV1alpha2 = "v1alpha2"
	// criVersionV1 represents CRI v1 version
	criVersionV1 = "v1"
	// criV1 represents CRI v1 service name
	criV1 = "runtime.v1.RuntimeService"
)

// RuntimeOperatorTool implements RuntimeOperator interface
type RuntimeOperatorTool struct {
	// EndpointType selects the runtime independently of a custom socket path.
	EndpointType int
	criConn      *grpc.ClientConn
	conn         *grpc.ClientConn
	criClient    interface{}
	client       interface{}
	// CriEndpoint CRI server endpoint
	CriEndpoint string
	// OciEndpoint containerd Server endpoint
	OciEndpoint string
	// Namespace the namespace of containerd
	Namespace string
	// UseCriBackup use cri back up address or not
	UseCriBackup bool
	// UseOciBackup use oci back up address or not
	UseOciBackup bool
	// criVersion caches the actual CRI version detected at runtime
	criVersion string
	// criVersionAtomic is the lock-free cache of the CRI version detected at runtime.
	criVersionAtomic atomic.Value
}

// getCriVersion returns the cached CRI version.
func (operator *RuntimeOperatorTool) getCriVersion() string {
	if version, ok := operator.criVersionAtomic.Load().(string); ok {
		return version
	}
	return operator.criVersion
}

// setCriVersion caches the CRI version detected at runtime
func (operator *RuntimeOperatorTool) setCriVersion(version string) {
	operator.criVersionAtomic.Store(version)
}

// Init initializes container runtime operator
func (operator *RuntimeOperatorTool) Init() error {
	start := syscall.Getuid()
	logger.Debugf("the init uid is:%d", start)
	if start != 0 {
		err := syscall.Setuid(0)
		if err != nil {
			return fmt.Errorf("raise uid failed: %v", err)
		}
		logger.Debugf("raise uid to:%d", 0)
		defer func() {
			err = syscall.Setuid(start)
			if err != nil {
				logger.Errorf("recover uid failed: %v", err)
			}
			logger.Debugf("recover uid to:%d", start)
		}()
	}
	if err := sockCheck(operator); err != nil {
		hwlog.RunLog.Error("check socket path failed")
		return err
	}

	if err := operator.initCriClient(); err != nil {
		return fmt.Errorf("init CRI client failed, %s", err)
	}

	if operator.EndpointType == EndpointTypeCrio {
		return nil
	}
	if err := operator.initOciClient(); err != nil {
		return fmt.Errorf("init OCI client failed, %s", err)
	}
	return nil
}

func (operator *RuntimeOperatorTool) initCriClient() error {
	criConn, err := GetConnection(operator.CriEndpoint)
	if err != nil || criConn == nil {
		msg := fmt.Sprintf("connecting to CRI server failed: %v", err)
		if operator.UseCriBackup {
			logger.Warnf("%v, will use cri-dockerd address to try again", msg)
			if utils.IsExist(strings.TrimPrefix(DefaultCRIDockerd, unixPre)) {
				criConn, err = GetConnection(DefaultCRIDockerd)
			}
		} else {
			logger.Warn(msg)
		}
	}
	if err != nil {
		return fmt.Errorf("connecting to CRI server failed: %v", err)
	}
	if operator.EndpointType != EndpointTypeCrio && operator.CriEndpoint == DefaultIsuladAddr {
		operator.criClient = isula.NewRuntimeServiceClient(criConn)
	} else {
		operator.criClient = v1alpha2.NewRuntimeServiceClient(criConn)
	}
	operator.criConn = criConn
	return nil
}

func (operator *RuntimeOperatorTool) initOciClient() error {
	conn, err := GetConnection(operator.OciEndpoint)
	if err != nil || conn == nil {
		msg := fmt.Sprintf("failed to get OCI connection: %v", err)
		if operator.UseOciBackup {
			logger.Warnf("%v, will use backup address to try again", msg)
			if utils.IsExist(strings.TrimPrefix(DefaultContainerdAddr, unixPre)) {
				conn, err = GetConnection(DefaultContainerdAddr)

			} else if utils.IsExist(strings.TrimPrefix(defaultDockerOnEuler, unixPre)) {
				conn, err = GetConnection(defaultDockerOnEuler)
			}
		} else {
			logger.Warn(msg)
		}
	}
	if err != nil {
		return fmt.Errorf("connecting to OCI server failed: %v", err)
	}
	if operator.OciEndpoint == DefaultIsuladAddr {
		operator.client = isula.NewContainerServiceClient(conn)
	} else {
		operator.client = v1.NewContainersClient(conn)
	}
	operator.conn = conn
	return nil
}

func sockCheck(operator *RuntimeOperatorTool) error {
	criPath := strings.TrimPrefix(operator.CriEndpoint, unixPre)
	if operator.EndpointType == EndpointTypeCrio && criPath == strings.TrimPrefix(DefaultCrioAddr, unixPre) {
		criPath = exporterutils.NormalizeVarRunPath(criPath)
	}
	absPath, err := utils.CheckPath(criPath)
	if err != nil {
		return err
	}
	if err := utils.DoCheckOwnerAndPermission(absPath, excludePermissions, 0); err != nil {
		return err
	}

	if operator.EndpointType == EndpointTypeCrio {
		operator.CriEndpoint = unixPre + absPath
		return nil
	}
	absPath, err = utils.CheckPath(strings.TrimPrefix(operator.OciEndpoint, unixPre))
	if err != nil {
		return err
	}
	if err := utils.DoCheckOwnerAndPermission(absPath, excludePermissions, 0); err != nil {
		return err
	}
	return nil
}

// Close closes container runtime operator
func (operator *RuntimeOperatorTool) Close() error {
	if operator.conn != nil {
		if err := operator.conn.Close(); err != nil {
			return err
		}
	}
	if operator.criConn != nil {
		return operator.criConn.Close()
	}
	return nil
}

// GetContainers returns all containers' IDs
func (operator *RuntimeOperatorTool) GetContainers(ctx context.Context) ([]*CommonContainer, error) {
	if utils.IsNil(operator.criClient) || operator.criConn == nil {
		return nil, errors.New("criClient is empty")
	}
	if client, ok := operator.criClient.(v1alpha2.RuntimeServiceClient); ok {
		return operator.getContainerdContainers(ctx, client)
	}
	if client, ok := operator.criClient.(isula.RuntimeServiceClient); ok {
		return getContainersByIsulad(ctx, client)
	}

	logger.Errorf("client %v is unexpected", operator.criClient)
	return nil, errors.New("unexpected client type")
}

func (operator *RuntimeOperatorTool) getContainerdContainers(ctx context.Context,
	client v1alpha2.RuntimeServiceClient) ([]*CommonContainer, error) {
	if operator.getCriVersion() == criVersionV1alpha2 {
		return getContainersByContainerdV1alpha2(ctx, client)
	}

	v1Client := criv1.NewRuntimeServiceClient(operator.criConn)
	containers, err := getContainersByContainerdV1(ctx, v1Client)
	if isUnimplementedError(err, criV1) {
		logger.Infof("CRI v1 not supported, falling back to v1alpha2")
		operator.setCriVersion(criVersionV1alpha2)
		return getContainersByContainerdV1alpha2(ctx, client)
	}
	if err == nil && operator.getCriVersion() == "" {
		operator.setCriVersion(criVersionV1)
	}
	return containers, err
}

func isUnimplementedError(err error, serviceName string) bool {
	if err == nil {
		return false
	}
	st, ok := status.FromError(err)
	if ok {
		return st.Code() == codes.Unimplemented && strings.Contains(st.Message(), serviceName)
	}
	errStr := err.Error()
	if strings.Contains(errStr, "code = Unimplemented") &&
		strings.Contains(errStr, "desc = ") && strings.Contains(errStr, serviceName) {
		return true
	}
	return false
}

// GetContainerInfoByID returns the OCI spec using the selected runtime API.
func (operator *RuntimeOperatorTool) GetContainerInfoByID(ctx context.Context, id string) (v1.Spec, error) {
	if operator.EndpointType == EndpointTypeCrio {
		info, err := operator.getCrioContainerInfo(ctx, id)
		if err != nil {
			return v1.Spec{}, err
		}
		return *info.RuntimeSpec, nil
	}
	if utils.IsNil(operator.client) || operator.conn == nil {
		return v1.Spec{}, errors.New("oci client is empty")
	}

	s := v1.Spec{}
	if client, ok := operator.client.(v1.ContainersClient); ok {
		resp, err := client.Get(setGrpcNamespaceHeader(ctx, operator.Namespace), &v1.GetContainerRequest{
			Id: id,
		})
		if err != nil {
			hwlog.RunLog.Error("get call OCI get method failed")
			return v1.Spec{}, err
		}
		if resp == nil || resp.Container == nil || resp.Container.Spec == nil ||
			resp.Container.Spec.Value == nil {
			hwlog.RunLog.Errorf("container spec is nil in OCI response, containerID: %s", id)
			return v1.Spec{}, errors.New("container spec is empty in OCI response")
		}
		if err = json.Unmarshal(resp.Container.Spec.Value, &s); err != nil {
			hwlog.RunLog.Error("unmarshal OCI response failed")
			return v1.Spec{}, err
		}
		return s, nil
	}

	return s, errors.New("unexpected containerd client")
}

// GetIsulaContainerInfoByID return isula container info
func (operator *RuntimeOperatorTool) GetIsulaContainerInfoByID(ctx context.Context,
	id string) (isula.ContainerJson, error) {
	containerJsonInfo := isula.ContainerJson{}
	if utils.IsNil(operator.client) || operator.conn == nil {
		return containerJsonInfo, errors.New("oci client is empty")
	}

	if client, ok := operator.client.(isula.ContainerServiceClient); ok {
		resp, err := client.Inspect(setGrpcNamespaceHeader(ctx, operator.Namespace), &isula.InspectContainerRequest{
			Id: id,
		})
		if err != nil {
			hwlog.RunLog.Error("call isula OCI Inspect method failed")
			return containerJsonInfo, err
		}
		if resp == nil {
			hwlog.RunLog.Errorf("isula inspect response is nil, containerID: %s", id)
			return containerJsonInfo, errors.New("isula inspect response is nil")
		}
		if err = json.Unmarshal([]byte(resp.ContainerJSON), &containerJsonInfo); err != nil {
			logger.Errorf("unmarshal err: %v", err)
			return containerJsonInfo, err
		}
		return containerJsonInfo, nil
	}

	return containerJsonInfo, errors.New("unexpected isula client")
}

// GetContainerPIDs returns the host process PIDs belonging to the given container.
// It queries the mounted container runtime socket (containerd Tasks API for
// docker/containerd, isulad Inspect for isula) instead of host /proc, which is
// not mounted in container mode.
func (operator *RuntimeOperatorTool) GetContainerPIDs(ctx context.Context, id string) ([]uint32, error) {
	if operator.EndpointType == EndpointTypeCrio {
		return operator.getCrioContainerPIDs(ctx, id)
	}
	if utils.IsNil(operator.client) || operator.conn == nil {
		return nil, errors.New("oci client is empty")
	}
	if _, ok := operator.client.(isula.ContainerServiceClient); ok {
		return operator.getIsulaContainerPIDs(ctx, id)
	}
	if _, ok := operator.client.(v1.ContainersClient); ok {
		return operator.getContainerdContainerPIDs(ctx, id)
	}
	logger.Errorf("client %v is unexpected", operator.client)
	return nil, errors.New("unexpected containerd client")
}

func (operator *RuntimeOperatorTool) getContainerdContainerPIDs(ctx context.Context, id string) ([]uint32, error) {
	tasksClient := v1.NewTasksClient(operator.conn)
	resp, err := tasksClient.ListPids(setGrpcNamespaceHeader(ctx, operator.Namespace), &v1.ListPidsRequest{
		ContainerId: id,
	})
	if err != nil {
		hwlog.RunLog.Error("call containerd Tasks ListPids method failed")
		return nil, err
	}
	pids := make([]uint32, 0, len(resp.Processes))
	for _, process := range resp.Processes {
		pids = append(pids, process.Pid)
	}
	return pids, nil
}

func (operator *RuntimeOperatorTool) getIsulaContainerPIDs(ctx context.Context, id string) ([]uint32, error) {
	containerJsonInfo, err := operator.GetIsulaContainerInfoByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if containerJsonInfo.State == nil {
		return nil, errors.New("container state is empty")
	}
	return []uint32{containerJsonInfo.State.Pid}, nil
}

// GetContainerType return container type
func (operator *RuntimeOperatorTool) GetContainerType() string {
	if operator.EndpointType == EndpointTypeCrio {
		return CrioContainer
	}
	if operator.OciEndpoint == DefaultIsuladAddr {
		return IsulaContainer
	}
	return DefaultContainer
}

type nsKey struct{}

func setGrpcNamespaceHeader(ctx context.Context, namespace string) context.Context {
	context.WithValue(ctx, nsKey{}, namespace)
	ns := metadata.Pairs(grpcHeader, namespace)
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		md = ns
	} else {
		md = metadata.Join(ns, md)
	}
	return metadata.NewOutgoingContext(ctx, md)
}

func getContainersByContainerdV1alpha2(ctx context.Context,
	client v1alpha2.RuntimeServiceClient) ([]*CommonContainer, error) {
	var allContainers []*CommonContainer
	request := genContainerRequestV1alpha2()
	r, err := client.ListContainers(ctx, request)
	if err != nil {
		hwlog.RunLog.Warn(err)
		return nil, err
	}
	for _, container := range r.Containers {
		allContainers = append(allContainers, &CommonContainer{
			Id:     container.Id,
			Labels: container.Labels,
		})
	}
	return allContainers, nil
}

func getContainersByContainerdV1(ctx context.Context, client criv1.RuntimeServiceClient) ([]*CommonContainer, error) {
	var allContainers []*CommonContainer
	request := genContainerRequestV1()
	r, err := client.ListContainers(ctx, request)
	if err != nil {
		hwlog.RunLog.Warn(err)
		return nil, err
	}
	for _, container := range r.Containers {
		allContainers = append(allContainers, &CommonContainer{
			Id:     container.Id,
			Labels: container.Labels,
		})
	}
	return allContainers, nil
}

func getContainersByIsulad(ctx context.Context, client isula.RuntimeServiceClient) ([]*CommonContainer, error) {
	var allContainers []*CommonContainer
	request := genIsulaRequest()
	r, err := client.ListContainers(ctx, request)
	if err != nil {
		hwlog.RunLog.Errorf("call isula ListContainers failed, err: %v", err)
		return nil, err
	}
	for _, container := range r.Containers {
		allContainers = append(allContainers, &CommonContainer{
			Id:     container.Id,
			Labels: container.Labels,
		})
	}
	return allContainers, nil
}

func genContainerRequestV1alpha2() *v1alpha2.ListContainersRequest {
	filter := &v1alpha2.ContainerFilter{}
	st := &v1alpha2.ContainerStateValue{}
	st.State = v1alpha2.ContainerState_CONTAINER_RUNNING
	filter.State = st
	request := &v1alpha2.ListContainersRequest{
		Filter: filter,
	}
	return request
}

func genContainerRequestV1() *criv1.ListContainersRequest {
	filter := &criv1.ContainerFilter{}
	st := &criv1.ContainerStateValue{}
	st.State = criv1.ContainerState_CONTAINER_RUNNING
	filter.State = st
	request := &criv1.ListContainersRequest{
		Filter: filter,
	}
	return request
}

func genIsulaRequest() *isula.ListContainersRequest {
	filter := &isula.ContainerFilter{}
	st := &isula.ContainerStateValue{}
	st.State = isula.ContainerState_CONTAINER_RUNNING
	filter.State = st
	request := &isula.ListContainersRequest{
		Filter: filter,
	}
	return request
}
