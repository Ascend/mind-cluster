# hccl.json File Description<a name="ZH-CN_TOPIC_0000002511346379"></a>

When training starts, Ascend Operator generates the RankTable file required for collective communication for training jobs. The collective communication domains are built based on the device IDs and IPs in the RankTable file to complete information exchange for collective communication.

- When using Ascend Operator ConfigMap to mount the RankTable, you need to create a ConfigMap named `rings-config-<job name>` in the YAML when creating a training job, and mount the ConfigMap to the `/user/serverid/devindex/config` path in the training container. Ascend Operator constructs the collective communication RankTable file for the job based on the `Annotation` information written by Ascend Device Plugin in the job Pod, writes its content into the ConfigMap, and maps it as the `"/user/serverid/devindex/config/hccl.json"` file in the training container.
- When using shared storage to mount the RankTable, you need to mount a shared storage or local storage directory in the YAML when creating a training job, and mount the directory to the `"/user/serverid/devindex/config"` path in the training container. Ascend Operator constructs the collective communication RankTable file for the job based on the `Annotation` information written by Ascend Device Plugin or volcano-scheduler in the job Pod, writes its content into the `"/shared storage or local storage directory/hccl.json"` file, and maps it as the `"/user/serverid/devindex/config/hccl.json"` file in the training container.
- Different products have different `hccl.json` file contents, as detailed below.

<!-- npu="910b,910" id1 -->
## <term>Atlas Training Products</term>, <term>Atlas A2 Training Products</term>, Atlas 800I A2, A200I A2 Box<a name="section19616113871318"></a>

The `hccl.json` file example is as follows:

```json
hccl.json:
----
{
    "status": "completed",  // Whether Ascend Operator has finished writing
    "server_list": [{    // Node List
        "device": [{   // NPU List
            "device_id": "0",  // NPU Device ID
            "device_ip": "192.168.101.xx",   // NPU Device IP
            "rank_id": "0" // Training Rank ID Corresponding to the NPU
        }, {
            "device_id": "1",
            "device_ip": "192.168.102.xx",
            "rank_id": "1"
        }, {
            "device_id": "2",
            "device_ip": "192.168.103.xx",
            "rank_id": "2"
        }, {
...
        }],
        "server_id": "xx-xx-xx-xx",   // AI Server Identifier, Globally Unique
        "host_ip": "xx.xx.xx.xx",      // Host IP Address of the AI Server
        "container_ip": "192.168.149.xx",   // Pod IP
    "hardware_type":"800I-A2-32G"       // Product Model
    }],
    "server_count": "1",   // Total Number of Servers for the Task
    "version": "1.0"
}
```
<!-- end id1 -->

<!-- npu="A3" id2 -->
## <term>Atlas A3 Training Products</term><a name="section285395510348"></a>

The following is an example of the `hccl.json` file:

```json
hccl.json:
----
{
    "status": "completed",  // Whether Ascend Operator has finished writing
    "server_list": [    // Node list
        {
            "device": [
                {
                    "device_id": "0",     // NPU device ID
                    "device_ip": "xx.xx.xx.xx",  // NPU device IP
                    "super_device_id": "37748736",   //NPU device ID
                    "rank_id": "0"             // Training rank ID Corresponding to the NPU
                },
...
                {
                    "device_id": "7",
                    "device_ip": "xx.xx.xx.xx",
                    "super_device_id": "38600711",
                    "rank_id": "7"
                }
            ],
            "server_id": "xx-xx-xx-xx",  //AI Server identifier, globally unique
            "host_ip": "xx.xx.xx.xx",      // Host IP address of the AI Server
            "container_ip": "192.168.149.xx",   // Pod IP
     "hardware_type":"800I-A3-64G"       // Product model
        }
    ],
    "server_count": "1",
    "version": "1.2",
    "super_pod_list": [   //SuperPoD list
        {
            "super_pod_id": "0",  //Logical SuperPoD ID
            "server_list": [
                {
                    "server_id": "xx-xx-xx-xx"   //AI Server identifier, globally unique
                }
            ]
        }
    ]
}
```
<!-- end id2 -->

<!-- npu="950" id3 -->
## <term>Ascend 950PR&950DT Products</term><a name="section285395514569"></a>

The `hccl.json` file example is as follows:

```json
hccl.json:
----
{
  "status": "completed", // Whether the Ascend Operator has finished writing
  "version": "2.0",
  "rank_count": 1,     // Number of ranks participating in training
  "rank_list": [       // Rank information list
    {
      "rank_id": 0,    // Training rank ID
      "local_id": 0,   // Associated with the ID in the topology file
      "device_id": 0,  // Physical ID
      "level_list": [
        {
          "net_layer": 0,   // Communication layer: 0 for intra-rack communication, 1 for intra-SuperPoD communication (absent in non-SuperPoD scenarios, where the large network layer serves as layer 1), 2 for the UBoE communication type, and 3 for RoCE communication
          "net_instance_id": "xx",          // Network ID
          "net_type": "TOPO_FILE_DESC",     // Network type, with values TOPO_FILE_DESC and CLOS. TOPO_FILE_DESC indicates querying the network type from a file, and CLOS indicates a CLOS network.
          "net_attr": "",                   // Network hierarchy, leave it empty
          "rank_addr_list": [
            {
              "addr_type": "EID",           // Address type
              "addr": "....",               // Address value
              "ports": ["x/x"],             // NPU port list
              "plane_id": "1"               // Network plane ID
            },
            ...
            {
              "addr_type": "EID",
              "addr": "....",
              "ports": ["x/x"],
              "plane_id": "xx"
            },
          ]
        },
        ...
      ]
    }
  ]
}
```
<!-- end id3 -->
