# Conversational O&M Using the WebUI<a name="ZH-CN_TOPIC_00000026faultdiagnosis08"></a>

The ClusterOps Agent ships with a conversational WebUI (Web User Interface) that works as soon as it is opened in a browser, with no frontend dependencies to install. Describe what you want to look up in one sentence in the input box (for example, "which faulty cards are on worker-1" or "what is the status of task train-77"). When an LLM is configured, the Agent calls tools on its own and streams the conclusion; when no LLM is configured, the page prompts you to configure a model first, and other functions are unaffected.

## Opening the Page<a name="sectionwebuiaccess"></a>

Access the following address in a browser (exposed externally through `NodePort 30443` of the Service `agent-core-ui`, which maps to HTTPS listener 9743 inside the component):

```shell
https://<node-IP>:30443/ui/
```

On the first visit, enter the shared WebUI token provided by the administrator on the login page (obtained from the Kubernetes Secret `agent-core-webui-token`). The self-signed certificate triggers a browser warning on the first visit, and you can continue after confirming it. For how to obtain the token and details about the certificate, see [Secure HTTPS Access](./07_https_access.md).

The page uses a layout of "new session button + conversation area + bottom input box". Click **+ New Session** to start a new topic; enter a question in the input box and click **Send** or press **Enter** (**Shift+Enter** inserts a line break). Sessions are kept in the component process: after the component restarts or the page is refreshed, the context is lost, so copy any conclusion you need to keep.

## Configuring the LLM<a name="sectionwebuillm"></a>

The conversational capability depends on an LLM, which is configured with the following command (only LLM services with an OpenAI-compatible interface are supported; the configuration takes effect immediately and does not require a component restart):

```shell
kubectl clusterops --create-llm-config
```

For detailed parameters, the environment variable approach, and precautions, see [Configuring and Clearing the LLM](./04_configuring_llm.md). After the configuration succeeds, refresh the page. The status badge in the lower-left corner of the page shows "LLM: Ready", and the conversation can start.

## Tool Calls in a Conversation<a name="sectionwebuitoolcard"></a>

When answering a question, the Agent calls backend tools (faulty devices, isolated devices, cluster resources, task status, and diagnosis). Each call is displayed above the answer as a collapsible tool card: when collapsed, it shows the tool name, status, and elapsed time; when expanded, it shows the status/tool/request ID labels and the complete returned content (the raw JSON returned by the tool, indented by two spaces; non-JSON content such as skill text is displayed as is), and the returned result can be copied.

When no LLM is configured, the page shows "No LLM configured, the conversation is unavailable; configure a model before use". After the configuration described above, the conversation resumes with the next message. For deterministic queries that do not need a model, use the kubectl command line to query the cluster and task status directly.

## Constraints and Recommendations<a name="sectionwebuilimits"></a>

- **Do not make a single session too long or run too many concurrent sessions**: every round of a conversation sends the complete history of that session to the LLM, so the more rounds, the slower the answer and the more model quota is consumed. Keep a single session to no more than 20 rounds; after that, click **+ New Session** to start a new topic. Do not run more than 4 concurrent sessions.
- **Only one diagnosis runs at a time for the same task**: sessions themselves consume almost no server resources. When a diagnosis is requested repeatedly for the same task (namespace plus task name), the later request is not executed again; the answer states that "the task is being diagnosed", and you can ask again later. Different tasks can be diagnosed in parallel.
- **One round of a conversation lasts at most 30 minutes**: a round covers the whole process from clicking **Send** to receiving the complete answer, including all reasoning steps of the model and all intermediate tool calls. A round that exceeds 30 minutes ends automatically with the page message "this round timed out", so narrow the scope of the question and try again.
- **A single fault diagnosis lasts at most 20 minutes**: fault diagnosis collects data node by node and is the most time-consuming tool call in a conversation (it may be called several times in one round). If one diagnosis exceeds 20 minutes, that diagnosis is treated as "aborted because the call exceeded the time limit"; the round is not interrupted, and the LLM continues to answer based on the information it has obtained. When a complete diagnosis conclusion is required, run the diagnosis with the kubectl command line instead.
- **An overly long tool result is truncated**: a single tool result is limited to 9000 characters, and the excess is not carried into the context. A note saying "truncated" appears at the end of the result, and the LLM states that the data is incomplete accordingly. When complete data is required, narrow the query scope (for example, specify a node) or use the kubectl command line instead.
- **When the LLM service is unreachable or rate-limited**: the page shows "the model service is unavailable" and the current answer is interrupted; tool queries and the kubectl command line are unaffected, and you can retry later.
