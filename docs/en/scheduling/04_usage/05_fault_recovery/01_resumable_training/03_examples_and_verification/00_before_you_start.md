# (Optional) Configuring Components<a name="ZH-CN_TOPIC_0000002511346449"></a>

If functions related to resumable training have already been configured when Ascend Device Plugin and NodeD are installed, you can skip this section. Otherwise, you need to configure [Ascend Device Plugin](#section14208511958) and [NodeD](#section162092113510).

**Configuring Ascend Device Plugin<a name="section14208511958"></a>**

Ascend Device Plugin can be started only as an image.

1. Modify the startup YAML file of the Ascend Device Plugin component according to the fault handling mode in use. Modify the bold parts as shown below.
    1. Rescheduling mode

        >[!NOTE]
        >In rescheduling mode, an exception of Ascend Device Plugin also triggers fault rescheduling.

        <pre codetype="yaml">
        ...
              containers:
              - image: ascend-k8sdeviceplugin:v{version}
                name: device-plugin-01
                resources:
                  requests:
                    memory: 500Mi
                    cpu: 500m
                  limits:
                    memory: 500Mi
                    cpu: 500m
                command: [ "/bin/bash", "-c", "--"]
                args: [ "device-plugin
                         <strong>-volcanoType=true                    # Volcano must be used in rescheduling scenarios</strong>
                         <strong>-autoStowing=true                    # This field is deprecated. Whether to enable automatic management. The default value is true. Setting it to false disables automatic management. When the chip health status changes from unhealthy to healthy, it will not be automatically added to the schedulable resource pool. When automatic management is disabled and the chip parameter-plane network recovers from a failure, it will not be automatically added to the schedulable resource pool. This feature only applies to Atlas training products</strong>
                         <strong>-listWatchPeriod=5                   # Set the health check interval, range [3,1800], in seconds</strong>
                         -logFile=/var/log/mindx-dl/devicePlugin/devicePlugin.log
                         -logLevel=0" ]
                securityContext:
                  privileged: true
                  readOnlyRootFilesystem: true
        ...</pre>

2. On the K8s management node, run the following command to start Ascend Device Plugin.

    ```shell
   # Replace {version} with the actual version number, for example, 26.3.0
    kubectl apply -f device-plugin-volcano-v{version}.yaml
    ```

**Configuring NodeD<a name="section162092113510"></a>**

Configure the interval for reporting the node status. You can manually modify the NodeD startup YAML file to configure the interval at which the node status is reported.

1. Go to the component decompression directory and run the following command to open the startup YAML file of the NodeD component.

    ```shell
   # Replace {version} with the actual version number, for example, 26.3.0
    vi noded-v{version}.yaml
    ```

2. Modify the `-reportInterval` parameter on the `args` line of the YAML file as follows:

    <pre codetype="yaml">
    ...
              env:
                - name: NODE_NAME
                  valueFrom:
                    fieldRef:
                      fieldPath: spec.nodeName
              imagePullPolicy: Never
              command: [ "/bin/bash", "-c", "--"]
              args: [ "/usr/local/bin/noded -logFile=/var/log/mindx-dl/noded/noded.log -logLevel=0 <strong>-reportInterval=5</strong>" ]
              securityContext:
                readOnlyRootFilesystem: true
                allowPrivilegeEscalation: true
              volumeMounts:
                - name: log-noded
    ...</pre>
